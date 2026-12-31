package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/Autumn-27/artex/db"
)

// improveTask adds a self-improvement goal to the task: the planner reviews its
// own execution so far (goals, findings, dead ends, the skill-gap report) and
// decides the next improvement itself — the operator only presses the button.
// It reuses the human-add-goal write path (AddGoal → NotifyGoal → reviveTask)
// with beginTaskOperation guarding against racing task deletion.
func (s *Server) improveTask(w http.ResponseWriter, r *http.Request) {
	t, ok := s.m.Task(r.PathValue("id"))
	if !ok {
		writeErr(w, 404, "task not found")
		return
	}
	if !s.engine.beginTaskOperation(t.ID) {
		writeErr(w, 409, "Task is being deleted; cannot add improvement goal")
		return
	}
	defer s.engine.decInflight(t.ID)

	var body struct {
		Note string `json:"note"`
	}
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, 400, "invalid JSON")
			return
		}
	}

	var b strings.Builder
	b.WriteString("Self-improvement pass (triggered by the operator): review this task's execution so far — goals, findings, intents, repeated dead ends — and improve your own attack approach for what comes next. Decide yourself which improvement is highest-value (for example: retune the attack-class stage priorities, probe a surface you skipped, drop an approach that kept failing, or route workers to specific catalog skills). Then record the concrete next steps as goals. Skill gaps recorded so far (skills agents asked for that do not exist — highest misses first):")
	gaps, err := s.m.PG().SkillGaps(r.Context(), 10)
	if err != nil || len(gaps) == 0 {
		b.WriteString(" none recorded")
	} else {
		for _, g := range gaps {
			fmt.Fprintf(&b, "\n- %s (agent %s, %d misses)", g.Skill, g.AgentKey, g.Misses)
		}
	}
	if note := strings.TrimSpace(body.Note); note != "" {
		b.WriteString("\nOperator note: " + note)
	}
	text := b.String()

	id, err := t.Store.AddGoal(map[string]any{"text": text}, "human")
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if of, _ := t.Store.OriginFactID(); of > 0 && id > 0 {
		_ = t.Store.Link(of, db.RelSpawns, id) // goal descends from the task root (origin fact)
	}
	t.NotifyGoal([]string{text}) // record a "human added a goal: …" trigger and wake the planner
	s.reviveTask(t)              // pull a completed/paused task back to running
	node, _ := t.Store.GetNode(id)
	if node == nil {
		writeErr(w, 500, "failed to read the goal back after writing")
		return
	}
	writeJSON(w, 200, goalDTO(node))
}
