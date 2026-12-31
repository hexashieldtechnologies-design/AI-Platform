package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The live attack catalog must stay well-formed and every class must point at a
// real playbook, otherwise the planner can dispatch a class a worker cannot
// resolve.
func TestAttackCatalogIsWellFormed(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range allAttackClasses() {
		if c.ID == "" || c.Name == "" || c.Surface == "" || c.Hint == "" {
			t.Errorf("class %q has an empty field: %+v", c.ID, c)
		}
		if seen[c.ID] {
			t.Errorf("duplicate attack class id %q", c.ID)
		}
		seen[c.ID] = true
		if _, ok := attackClassByID(c.ID); !ok {
			t.Errorf("attackClassByID(%q) not found", c.ID)
		}
		if _, ok := assessmentPlaybookByID(c.Playbook); !ok {
			t.Errorf("class %q points at unknown playbook %q", c.ID, c.Playbook)
		}
		if c.Stage < 1 || c.Stage > 9 {
			t.Errorf("class %q has stage %d outside 1..9", c.ID, c.Stage)
		}
		for _, s := range c.Skills {
			if fi, err := os.Stat(filepath.Join("..", "skills", s)); err != nil || !fi.IsDir() {
				t.Errorf("class %q names skill %q but skills/%s does not exist", c.ID, s, s)
			}
		}
	}
	if len(allAttackClasses()) < 20 {
		t.Errorf("attack catalog too small: %d", len(allAttackClasses()))
	}
	if got := attackClassIDs(); !strings.Contains(got, "sqli") {
		t.Errorf("attackClassIDs missing sqli: %q", got)
	}
	if summary := attackClassSummary(); !strings.Contains(summary, "ssrf") {
		t.Errorf("attackClassSummary missing ssrf")
	}
}

// The planner prompt must carry the live-lane loop contract, so the model sees
// the catalog and the dispatch/stop rules even with a customized planner body.
func TestPlannerPromptCarriesAttackClassSpec(t *testing.T) {
	sys := plannerSystem("goal", t.TempDir(), t.TempDir())
	for _, marker := range []string{
		"Attack-class catalog",
		"attack_class",
		"Available attack classes",
		"Roadmap (dispatch in stage order",
		"Attack mindset (how to think on every wake)",
		"skills/",
	} {
		if !strings.Contains(sys, marker) {
			t.Errorf("planner system prompt missing %q", marker)
		}
	}
}

// A review-only intent must never also carry an attack class: the two lanes are
// mutually exclusive and the tool rejects the combination.
func TestAddIntentRejectsAttackClassWithReviewOnly(t *testing.T) {
	ts := &ToolSet{}
	if _, err := ts.addOneIntent(intentItem{Summary: "x", ReviewOnly: true, Specialist: "agent_a", AttackClass: "sqli"}); err == nil {
		t.Fatal("expected error for review_only + attack_class")
	}
	if _, err := ts.addOneIntent(intentItem{Summary: "x", AttackClass: "not-a-class"}); err == nil {
		t.Fatal("expected error for an unknown attack class")
	}
}
