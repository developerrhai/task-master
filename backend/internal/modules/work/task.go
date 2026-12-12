package work

import (
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/rhai/taskmanager/backend/internal/apperror"
	"github.com/rhai/taskmanager/backend/internal/database"
)

type TaskInput struct {
	Title       string      `json:"title" validate:"required,max=200"`
	ProjectID   uuid.UUID   `json:"project_id" validate:"required"`
	ItemID      *uuid.UUID  `json:"item_id"`
	ParentID    *uuid.UUID  `json:"parent_id"`
	Type        string      `json:"type" validate:"oneof=General Design Part Assembly"`
	OwnerID     uuid.UUID   `json:"owner_id" validate:"required"`
	ReviewerID  *uuid.UUID  `json:"reviewer_id"`
	Status      string      `json:"status" validate:"oneof=Backlog 'In progress' Review Blocked Done"`
	Priority    string      `json:"priority" validate:"oneof=Low Medium High Critical"`
	StartDate   string      `json:"start_date" validate:"date"`
	DueDate     string      `json:"due_date" validate:"date"`
	Estimate    float64     `json:"estimate" validate:"min=0,max=100000"`
	ProgressPct int         `json:"progress_pct" validate:"min=0,max=99"`
	Rev         string      `json:"rev" validate:"required,max=20"`
	URL         string      `json:"url" validate:"max=1000"`
	Approval    bool        `json:"approval"`
	Stage       string      `json:"stage" validate:"max=40"`
	Discipline  string      `json:"discipline" validate:"max=100"`
	Tags        string      `json:"tags" validate:"max=200"`
	Description string      `json:"description" validate:"max=5000"`
	Acceptance  string      `json:"acceptance" validate:"max=5000"`
	Blocker     string      `json:"blocker" validate:"max=2000"`
	Checklist   []string    `json:"checklist" validate:"max=100,dive,max=300"`
	Deps        []uuid.UUID `json:"deps" validate:"max=50"`
	Version     int         `json:"version"`
}

func sameID(a, b *uuid.UUID) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

// SaveTask creates (id nil) or edits a task.
func (s *State) SaveTask(id *uuid.UUID, in TaskInput) error {
	trim(&in.Title, &in.Rev, &in.URL, &in.Blocker, &in.Tags, &in.Discipline)
	var old Task
	var t *Task
	if id == nil {
		if !s.manager() {
			return denied("Ask your manager to create and assign the task.")
		}
		old = Task{Approval: true}
		t = &Task{ID: database.NewID(), Code: s.nextCode()}
	} else {
		var err error
		if t, err = s.task(*id); err != nil {
			return err
		}
		if !s.canEdit(t) {
			return denied("Only the assigned engineer or a manager can edit this task.")
		}
		if t.Version != in.Version {
			return apperror.Stale()
		}
		old = clone(t)
	}

	n := *t
	n.Title, n.ProjectID, n.ItemID, n.ParentID, n.Type = in.Title, in.ProjectID, in.ItemID, in.ParentID, in.Type
	n.OwnerID, n.ReviewerID, n.Status, n.Priority = in.OwnerID, in.ReviewerID, in.Status, in.Priority
	n.StartDate, n.DueDate, n.Estimate, n.ProgressPct, n.Rev = in.StartDate, in.DueDate, in.Estimate, in.ProgressPct, in.Rev
	n.URL, n.Approval, n.Stage, n.Discipline, n.Tags = in.URL, in.Approval, in.Stage, in.Discipline, in.Tags
	n.Description, n.Acceptance, n.Blocker = in.Description, in.Acceptance, in.Blocker
	n.Deps = slices.Clone(in.Deps)
	if n.Deps == nil {
		n.Deps = []uuid.UUID{}
	}
	n.Checks = []Check{}
	for _, text := range in.Checklist {
		if text = strings.TrimSpace(text); text == "" {
			continue
		}
		done := slices.ContainsFunc(old.Checks, func(c Check) bool { return c.Text == text && c.Done })
		n.Checks = append(n.Checks, Check{Text: text, Done: done})
	}

	p, err := s.project(n.ProjectID)
	if err != nil {
		return err
	}
	if p.Phase == "Closed" {
		return rule("Reopen the project before adding or updating tasks.")
	}
	if n.Title == "" || n.Rev == "" {
		return apperror.Field("title", "Title and revision cannot be blank.")
	}
	if n.Status == "Blocked" && n.Blocker == "" {
		return apperror.Field("blocker", "Describe the blocker or delay reason.")
	}
	if err := requireDates(n.StartDate, n.DueDate); err != nil {
		return err
	}
	if n.URL != "" && !strings.HasPrefix(strings.ToLower(n.URL), "https://") {
		return apperror.Field("url", "Document URL must start with https://")
	}
	if !s.activeUser(n.OwnerID) && n.OwnerID != old.OwnerID {
		return apperror.Field("owner_id", "Choose an active team member.")
	}
	if n.ReviewerID != nil && !s.activeUser(*n.ReviewerID) && !sameID(n.ReviewerID, old.ReviewerID) {
		return apperror.Field("reviewer_id", "Choose an active team member.")
	}
	if err := s.checkItemLink(&n, old.ItemID); err != nil {
		return err
	}
	for _, d := range n.Deps {
		if x := s.Tasks.Get(d); x == nil || x.ProjectID != n.ProjectID || d == n.ID {
			return apperror.Field("deps", "Predecessors must belong to the same project.")
		}
	}
	if n.ParentID != nil {
		parent := s.Tasks.Get(*n.ParentID)
		if parent == nil || parent.ProjectID != n.ProjectID || parent.ID == n.ID {
			return apperror.Field("parent_id", "Parent task must belong to the same project.")
		}
		if parent.Status == "Done" {
			return rule("Reopen the parent task before adding or changing subtasks.")
		}
	}

	dependents := slices.DeleteFunc(slices.Clone(s.Tasks.Rows), func(x *Task) bool { return !slices.Contains(x.Deps, n.ID) })
	if id != nil {
		if !s.manager() && (n.OwnerID != old.OwnerID || !sameID(n.ReviewerID, old.ReviewerID) || n.ProjectID != old.ProjectID ||
			!sameID(n.ParentID, old.ParentID) || n.DueDate != old.DueDate || n.StartDate != old.StartDate ||
			n.Estimate != old.Estimate || n.Approval != old.Approval) {
			return denied("Ask your manager to change assignments, dates, estimates or review requirements.")
		}
		if n.ProjectID != old.ProjectID && len(dependents) > 0 {
			return rule("Dependent tasks prevent moving this task to another project.")
		}
		reviewed := n.Title != old.Title || n.Description != old.Description || n.Acceptance != old.Acceptance ||
			!sameID(n.ItemID, old.ItemID) || n.ProjectID != old.ProjectID || n.Type != old.Type || n.Rev != old.Rev ||
			!sameID(n.ReviewerID, old.ReviewerID) || n.OwnerID != old.OwnerID || n.URL != old.URL || n.Approval != old.Approval ||
			!slices.Equal(n.Checks, old.Checks) || !slices.Equal(n.Deps, old.Deps)
		if reviewed {
			n.ApprovedRev, n.ApprovedBy = "", ""
		}
		if old.Status == "Done" && n.Status != "Done" && slices.ContainsFunc(dependents, func(x *Task) bool {
			return x.Status != "Backlog" && x.Status != "Blocked"
		}) {
			return rule("Move dependent tasks back to Backlog or Blocked before reopening this task.")
		}
	}

	*t = n
	if id == nil {
		s.Tasks.Add(t)
		s.history(t, s.P.Name, "Task created")
	} else {
		s.history(t, s.P.Name, "Task updated; revision "+t.Rev)
		if old.Status == "Done" && t.Status != "Done" {
			s.reopenMilestones(t.ID)
		}
	}
	if err := s.checkCycles(); err != nil {
		return err
	}
	if (t.Status == "In progress" || t.Status == "Review" || t.Status == "Done") && !s.depsDone(t) {
		return rule("Predecessor tasks must be Done before starting, reviewing or completing this task.")
	}
	if t.Status == "Done" && old.Status != "Done" {
		if err := s.gateError(t); err != nil {
			return err
		}
	}
	action := "Task updated"
	if id == nil {
		action = "Task created"
	}
	s.log(action, t.Code)
	return nil
}

func (s *State) checkItemLink(t *Task, previous *uuid.UUID) error {
	item := s.item(t.ItemID)
	if t.ItemID != nil && (item == nil || item.ProjectID != t.ProjectID) {
		return apperror.Field("item_id", "Linked item must belong to the selected project.")
	}
	if (t.Type == "Part" || t.Type == "Assembly") && (item == nil || item.Type != t.Type) {
		return apperror.Field("item_id", t.Type+" task requires a matching "+strings.ToLower(t.Type)+" item.")
	}
	if item != nil && item.Status == "Released" {
		return rule("Reopen the released item before adding or editing its tasks.")
	}
	if s.released(previous) {
		return rule("Reopen the original released item before editing its task.")
	}
	return nil
}

// DeleteTask removes a task that nothing else depends on.
func (s *State) DeleteTask(id uuid.UUID) error {
	if err := s.requireManager(); err != nil {
		return err
	}
	t, err := s.task(id)
	if err != nil {
		return err
	}
	linked := slices.ContainsFunc(s.Milestones.Rows, func(m *Milestone) bool { return slices.Contains(m.TaskIDs, id) }) ||
		slices.ContainsFunc(s.Risks.Rows, func(r *Risk) bool { return r.TaskID != nil && *r.TaskID == id }) ||
		slices.ContainsFunc(s.Documents.Rows, func(d *Document) bool { return d.TaskID != nil && *d.TaskID == id })
	if linked {
		return rule("This task is linked to control records and must be retained.")
	}
	if slices.ContainsFunc(s.Recurring.Rows, func(r *Recurring) bool { return r.LastTaskID != nil && *r.LastTaskID == id }) {
		return rule("This task is referenced by a recurring schedule and must be retained.")
	}
	if slices.ContainsFunc(s.Tasks.Rows, func(x *Task) bool { return x.ParentID != nil && *x.ParentID == id }) {
		return rule("Remove or reassign subtasks before deleting the parent.")
	}
	if t.Status == "Done" || s.released(t.ItemID) ||
		slices.ContainsFunc(s.Tasks.Rows, func(x *Task) bool { return slices.Contains(x.Deps, id) }) {
		return rule("Completed, released or depended-on tasks cannot be deleted.")
	}
	s.Tasks.Remove(id)
	s.log("Deleted task", t.Code)
	return nil
}
