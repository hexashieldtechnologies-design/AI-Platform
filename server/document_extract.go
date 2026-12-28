package server

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	pdf "github.com/ledongthuc/pdf"
)

const (
	maxDocumentSourceBytes = 32 << 20
	maxDocumentExpanded    = 64 << 20
	maxDocumentTextBytes   = 2 << 20
	maxDocumentPages       = 500
)

var htmlTagPattern = regexp.MustCompile(`(?s)<[^>]*>`)
var htmlNonContentPattern = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script\s*>|<style\b[^>]*>.*?</style\s*>`)

// extractDocumentText creates a bounded, plain-text representation for common
// document formats. Original uploads are retained independently, so extraction
// failures never lose the file. The bool reports whether this is a format we
// attempted to parse; note is user-facing and may describe why no text exists.
func extractDocumentText(path string) (text string, attempted bool, note string) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".pdf":
		return extractPDFText(path)
	case ".docx", ".pptx", ".xlsx", ".odt", ".ods", ".odp":
		if ext == ".xlsx" {
			return extractXLSXText(path)
		}
		return extractOpenXMLText(path)
	case ".html", ".htm":
		data, err := readBoundedFile(path, maxDocumentSourceBytes)
		if err != nil {
			return "", true, "The document is too large to prepare a text copy (32 MiB limit)."
		}
		withoutCode := htmlNonContentPattern.ReplaceAllString(string(data), " ")
		extracted := html.UnescapeString(htmlTagPattern.ReplaceAllString(withoutCode, " "))
		return limitDocumentText(extracted)
	case ".rtf":
		data, err := readBoundedFile(path, maxDocumentSourceBytes)
		if err != nil {
			return "", true, "The document is too large to prepare a text copy (32 MiB limit)."
		}
		return extractRTFText(string(data))
	default:
		return "", false, ""
	}
}

func extractXLSXText(path string) (string, bool, string) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return "", true, "This spreadsheet could not be opened. The original file is still attached."
	}
	defer zr.Close()

	var sharedPart *zip.File
	sheets := make([]*zip.File, 0)
	var expanded uint64
	for _, file := range zr.File {
		name := strings.ToLower(filepath.ToSlash(file.Name))
		if name != "xl/sharedstrings.xml" && !(strings.HasPrefix(name, "xl/worksheets/") && strings.HasSuffix(name, ".xml") && !strings.Contains(name, "/_rels/")) {
			continue
		}
		if file.UncompressedSize64 > maxDocumentExpanded-expanded {
			return "", true, "This spreadsheet expands beyond the 64 MiB safety limit. The original file is still attached."
		}
		expanded += file.UncompressedSize64
		if name == "xl/sharedstrings.xml" {
			sharedPart = file
		} else {
			sheets = append(sheets, file)
		}
	}
	if len(sheets) == 0 {
		return "", true, "No readable spreadsheet sheets were found. The original file is still attached."
	}

	shared := []string{}
	if sharedPart != nil {
		data, err := readZipPart(sharedPart, maxDocumentExpanded)
		if err != nil {
			return "", true, "Spreadsheet text could not be read safely. The original file is still attached."
		}
		var doc struct {
			Items []struct {
				Text string `xml:"t"`
				Runs []struct {
					Text string `xml:"t"`
				} `xml:"r"`
			} `xml:"si"`
		}
		if err := xml.Unmarshal(data, &doc); err != nil {
			return "", true, "Spreadsheet text could not be parsed. The original file is still attached."
		}
		shared = make([]string, 0, len(doc.Items))
		for _, item := range doc.Items {
			value := item.Text
			for _, run := range item.Runs {
				value += run.Text
			}
			shared = append(shared, value)
		}
	}

	var out strings.Builder
	for i, part := range sheets {
		data, err := readZipPart(part, maxDocumentExpanded)
		if err != nil {
			continue
		}
		var sheet struct {
			Rows []struct {
				Cells []struct {
					Ref   string `xml:"r,attr"`
					Type  string `xml:"t,attr"`
					Value string `xml:"v"`
					Form  string `xml:"f"`
					Inline struct {
						Text string `xml:"t"`
						Runs []struct {
							Text string `xml:"t"`
						} `xml:"r"`
					} `xml:"is"`
				} `xml:"c"`
			} `xml:"sheetData>row"`
		}
		if err := xml.Unmarshal(data, &sheet); err != nil {
			continue
		}
		fmt.Fprintf(&out, "\nSheet %d (%s):\n", i+1, filepath.Base(part.Name))
		for _, row := range sheet.Rows {
			for _, cell := range row.Cells {
				value := cell.Value
				if cell.Type == "s" {
					index, err := strconv.Atoi(value)
					if err == nil && index >= 0 && index < len(shared) {
						value = shared[index]
					}
				} else if cell.Type == "inlineStr" {
					value = cell.Inline.Text
					for _, run := range cell.Inline.Runs {
						value += run.Text
					}
				}
				if value == "" && cell.Form != "" {
					value = "=" + cell.Form
				}
				if value != "" {
					fmt.Fprintf(&out, "%s: %s\n", cell.Ref, value)
				}
			}
			if out.Len() > maxDocumentTextBytes {
				break
			}
		}
		if out.Len() > maxDocumentTextBytes {
			break
		}
	}
	return limitDocumentText(out.String())
}

func readZipPart(part *zip.File, limit int64) ([]byte, error) {
	rc, err := part.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("archive part exceeds %d bytes", limit)
	}
	return data, nil
}

func extractPDFText(path string) (text string, attempted bool, note string) {
	defer func() {
		if recover() != nil {
			text = ""
			attempted = true
			note = "This PDF could not be safely parsed. The original file is still attached."
		}
	}()
	info, err := os.Stat(path)
	if err != nil {
		return "", true, "Could not read the uploaded PDF."
	}
	if info.Size() > maxDocumentSourceBytes {
		return "", true, "This PDF is larger than the 32 MiB text-extraction limit. The original file is still attached."
	}
	f, reader, err := pdf.Open(path)
	if err != nil {
		return "", true, "This PDF could not be parsed. The original file is still attached."
	}
	defer f.Close()
	if reader.NumPage() > maxDocumentPages {
		return "", true, fmt.Sprintf("This PDF has more than %d pages, so it was not expanded into chat text. The original file is still attached.", maxDocumentPages)
	}
	plain, err := reader.GetPlainText()
	if err != nil {
		return "", true, "Text could not be extracted from this PDF. The original file is still attached."
	}
	data, err := io.ReadAll(io.LimitReader(plain, maxDocumentTextBytes+1))
	if err != nil {
		return "", true, "Text could not be read from this PDF. The original file is still attached."
	}
	return limitDocumentText(string(data))
}

func extractOpenXMLText(path string) (string, bool, string) {
	ext := strings.ToLower(filepath.Ext(path))
	zr, err := zip.OpenReader(path)
	if err != nil {
		return "", true, "This office document could not be opened. The original file is still attached."
	}
	defer zr.Close()

	parts := make([]*zip.File, 0)
	var expanded uint64
	for _, file := range zr.File {
		if !documentXMLPart(ext, file.Name) {
			continue
		}
		if file.UncompressedSize64 > maxDocumentExpanded-expanded {
			return "", true, "This office document expands beyond the 64 MiB safety limit. The original file is still attached."
		}
		expanded += file.UncompressedSize64
		parts = append(parts, file)
	}
	if len(parts) == 0 {
		return "", true, "No readable document text was found. The original file is still attached."
	}

	var out strings.Builder
	for _, part := range parts {
		rc, err := part.Open()
		if err != nil {
			continue
		}
		decoder := xml.NewDecoder(io.LimitReader(rc, int64(maxDocumentExpanded)+1))
		for {
			token, err := decoder.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				break
			}
			switch value := token.(type) {
			case xml.StartElement:
				if isDocumentBlock(value.Name.Local) {
					out.WriteByte('\n')
				}
			case xml.CharData:
				chunk := strings.TrimSpace(string(value))
				if chunk != "" {
					out.WriteString(chunk)
					out.WriteByte(' ')
				}
			case xml.EndElement:
				if isDocumentBlock(value.Name.Local) {
					out.WriteByte('\n')
				}
			}
			if out.Len() > maxDocumentTextBytes {
				break
			}
		}
		_ = rc.Close()
		if out.Len() > maxDocumentTextBytes {
			break
		}
	}
	return limitDocumentText(out.String())
}

func documentXMLPart(ext, name string) bool {
	name = strings.ToLower(filepath.ToSlash(name))
	switch ext {
	case ".docx":
		return strings.HasPrefix(name, "word/") && strings.HasSuffix(name, ".xml") && !strings.Contains(name, "/_rels/")
	case ".pptx":
		return (strings.HasPrefix(name, "ppt/slides/") || strings.HasPrefix(name, "ppt/notesslides/")) && strings.HasSuffix(name, ".xml") && !strings.Contains(name, "/_rels/")
	case ".xlsx":
		return (name == "xl/sharedstrings.xml" || strings.HasPrefix(name, "xl/worksheets/") || strings.HasPrefix(name, "xl/charts/")) && strings.HasSuffix(name, ".xml") && !strings.Contains(name, "/_rels/")
	case ".odt", ".ods", ".odp":
		return name == "content.xml"
	default:
		return false
	}
}

func isDocumentBlock(name string) bool {
	switch strings.ToLower(name) {
	case "p", "tr", "row", "slide", "sheet", "table-row":
		return true
	default:
		return false
	}
}

func extractRTFText(data string) (string, bool, string) {
	var out strings.Builder
	for i := 0; i < len(data); {
		switch data[i] {
		case '{', '}':
			i++
		case '\\':
			i++
			if i >= len(data) {
				break
			}
			if data[i] == '\\' || data[i] == '{' || data[i] == '}' {
				out.WriteByte(data[i])
				i++
				continue
			}
			if data[i] == '\'' && i+2 < len(data) {
				// Preserve common ASCII RTF escapes. Non-ASCII encoded bytes are
				// left out rather than guessed at with the wrong document charset.
				var value byte
				if _, err := fmt.Sscanf(data[i+1:i+3], "%02x", &value); err == nil && value >= 0x20 && value < 0x7f {
					out.WriteByte(value)
				}
				i += 3
				continue
			}
			start := i
			for i < len(data) && ((data[i] >= 'a' && data[i] <= 'z') || (data[i] >= 'A' && data[i] <= 'Z')) {
				i++
			}
			command := strings.ToLower(data[start:i])
			for i < len(data) && (data[i] == '-' || (data[i] >= '0' && data[i] <= '9')) {
				i++
			}
			if i < len(data) && data[i] == ' ' {
				i++
			}
			if command == "par" || command == "line" || command == "tab" {
				out.WriteByte('\n')
			}
		default:
			out.WriteByte(data[i])
			i++
		}
	}
	return limitDocumentText(out.String())
}

func readBoundedFile(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("document exceeds %d bytes", limit)
	}
	return data, nil
}

func limitDocumentText(text string) (string, bool, string) {
	text = strings.ToValidUTF8(text, "�")
	text = strings.TrimSpace(text)
	if text == "" {
		return "", true, "No selectable text was found. If this is a scan, run OCR or attach a text-based copy. The original file is still attached."
	}
	if len(text) <= maxDocumentTextBytes {
		return text, true, ""
	}
	text = text[:maxDocumentTextBytes]
	for !utf8.ValidString(text) {
		text = text[:len(text)-1]
	}
	return text + "\n\n[Document text truncated at 2 MiB.]", true, ""
}

// writeExtractedDocumentText stores extracted text beside the source document.
// Files are private to the application user on filesystems that enforce modes.
func writeExtractedDocumentText(sourcePath, text string) (string, error) {
	textPath := sourcePath + ".txt"
	if err := os.WriteFile(textPath, bytes.TrimSpace([]byte(text)), 0o600); err != nil {
		return "", err
	}
	return textPath, nil
}
