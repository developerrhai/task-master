package work

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/google/uuid"
)

// descendants lists every child part / assembly below an item.
func (s *State) descendants(item uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	var walk func(uuid.UUID)
	walk = func(id uuid.UUID) {
		for _, i := range s.Items.Rows {
			if i.ParentID != nil && *i.ParentID == id && !slices.Contains(out, i.ID) {
				out = append(out, i.ID)
				walk(i.ID)
			}
		}
	}
	walk(item)
	return out
}

func (s *State) depsDone(t *Task) bool {
	return !slices.ContainsFunc(t.Deps, func(d uuid.UUID) bool {
		x := s.Tasks.Get(d)
		return x == nil || x.Status != "Done"
	})
}

func (s *State) openSubtasks(t *Task) bool {
	return slices.ContainsFunc(s.Tasks.Rows, func(x *Task) bool { return x.ParentID != nil && *x.ParentID == t.ID && x.Status != "Done" })
}

// controlGate: blocking risks and engineering changes that are still open.
func (s *State) controlGate(t *Task) []string {
	var out []string
	if slices.ContainsFunc(s.Risks.Rows, func(r *Risk) bool {
		return r.Blocking && r.Status != "Closed" && r.ProjectID == t.ProjectID && (r.TaskID == nil || *r.TaskID == t.ID)
	}) {
		out = append(out, "Close blocking risks")
	}
	if t.ItemID != nil && slices.ContainsFunc(s.Changes.Rows, func(c *Change) bool {
		return c.ItemID == *t.ItemID && (c.Status == "Submitted" || c.Status == "Approved")
	}) {
		out = append(out, "Close active engineering change requests")
	}
	return out
}

// gate lists why a task cannot be completed yet. Empty means it may be marked Done.
func (s *State) gate(t *Task) []string {
	out := []string{}
	if s.timerOn(t.ID) != nil {
		out = append(out, "Stop the work timer and record actual hours")
	}
	if s.openSubtasks(t) {
		out = append(out, "Complete all subtasks")
	}
	if !s.depsDone(t) {
		out = append(out, "Complete all predecessor tasks")
	}
	if !checklistDone(t) {
		out = append(out, "Complete every checklist item")
	}
	if t.Approval && t.ApprovedRev != t.Rev {
		out = append(out, "Approve the current revision")
	}
	if t.Type == "Assembly" && t.ItemID != nil {
		children := s.descendants(*t.ItemID)
		if slices.ContainsFunc(s.Items.Rows, func(i *Item) bool { return slices.Contains(children, i.ID) && i.Status != "Released" }) {
			out = append(out, "Release all child parts / assemblies")
		}
	}
	return append(out, s.controlGate(t)...)
}

func (s *State) gateError(t *Task) error {
	if reasons := s.gate(t); len(reasons) > 0 {
		return rule("%s.", strings.Join(reasons, ". "))
	}
	return nil
}

func checklistDone(t *Task) bool {
	return !slices.ContainsFunc(t.Checks, func(c Check) bool { return !c.Done })
}

func progress(t *Task) int {
	if t.Status == "Done" {
		return 100
	}
	if len(t.Checks) == 0 {
		return min(99, t.ProgressPct)
	}
	done := 0
	for _, c := range t.Checks {
		if c.Done {
			done++
		}
	}
	return int(math.Round(float64(done) / float64(len(t.Checks)) * 100))
}

// reopenMilestones withdraws sign-off of milestones that depend on a task that is no longer Done.
func (s *State) reopenMilestones(taskID uuid.UUID) {
	for _, m := range s.Milestones.Rows {
		if m.Status == "Complete" && slices.Contains(m.TaskIDs, taskID) {
			m.Status, m.SignedBy = "In progress", ""
		}
	}
}

// invalidate clears the approval after a change to reviewed work.
func (s *State) invalidate(t *Task) {
	if t.Status == "Done" {
		s.reopenMilestones(t.ID)
		t.Status = "Review"
	}
	t.ApprovedRev, t.ApprovedBy = "", ""
}

// checkCycles verifies predecessors and subtasks together never form a loop.
func (s *State) checkCycles() error {
	const active, done = 1, 2
	mark := map[uuid.UUID]int{}
	var visit func(*Task) error
	visit = func(t *Task) error {
		switch mark[t.ID] {
		case active:
			return rule("Parent / dependency cycle detected. Choose other predecessors.")
		case done:
			return nil
		}
		mark[t.ID] = active
		edges := slices.Clone(t.Deps)
		for _, x := range s.Tasks.Rows {
			if x.ParentID != nil && *x.ParentID == t.ID {
				edges = append(edges, x.ID)
			}
		}
		for _, id := range edges {
			if next := s.Tasks.Get(id); next != nil {
				if err := visit(next); err != nil {
					return err
				}
			}
		}
		mark[t.ID] = done
		return nil
	}
	for _, t := range s.Tasks.Rows {
		if err := visit(t); err != nil {
			return err
		}
	}
	return nil
}

func (s *State) nextCode() string {
	highest := 0
	for _, t := range s.Tasks.Rows {
		var n int
		if _, err := fmt.Sscanf(t.Code, "ENG-%d", &n); err == nil {
			highest = max(highest, n)
		}
	}
	return fmt.Sprintf("ENG-%04d", highest+1)
}

// describe fills the computed fields of every task for a response.
func (s *State) describe() {
	for _, t := range s.Tasks.Rows {
		t.Actual, t.Progress, t.Gate = s.actual(t.ID), progress(t), s.gate(t)
	}
}
