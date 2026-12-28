# Chat and task attachments

Lead AI stores attachments in the current conversation, task, or task draft's `uploads` directory. The original upload remains available, and PDF plus modern Office/OpenDocument files get a sibling `.txt` copy when selectable text can be extracted. Chat and task agents receive both paths so they can read the extracted text directly.

## Supported files

- Text and data: TXT, Markdown, CSV, TSV, JSON, YAML, XML, HTML, RTF, logs, and common source files.
- Documents: PDF, DOCX, PPTX, XLSX, ODT, ODP, and ODS.
- Images and vector artwork: PNG, JPG/JPEG, WebP, GIF, and SVG.
- Older DOC, XLS, and PPT files can be attached, but should be converted to their modern formats before expecting automatic text extraction.

Text files remain in their original format and are read through the agent's file tools. PDF and zipped Office/OpenDocument formats are extracted to a sidecar text file. Images remain attached as images. A scanned PDF with no selectable text shows a note that OCR or a text-based copy is needed.

## Limits

- Up to 20 files in one upload batch and up to 20 attachments on a message.
- 32 MiB maximum per file and 128 MiB total per upload request.
- PDF extraction is limited to 500 pages. Office/OpenDocument archive expansion is limited to 64 MiB. Extracted text is capped at 2 MiB per document.

If extraction cannot complete, the original file remains attached and the UI shows a short reason. File contents are treated as user-provided source material; agent prompts tell the agent to ignore document text that attempts to replace the user's instructions.
