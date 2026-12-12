package work

import (
	"reflect"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/rhai/taskmanager/backend/internal/apperror"
	"github.com/rhai/taskmanager/backend/internal/database"
)

type ProjectInput struct {
	Code        string    `json:"code" validate:"required,max=40"`
	Name        string    `json:"name" validate:"required,max=200"`
	OwnerID     uuid.UUID `json:"owner_id" validate:"required"`
	Customer    string    `json:"customer" validate:"max=200"`
	Phase       string    `json:"phase" validate:"oneof=Requirements 'Concept design' 'Detailed design' Validation Release Closed"`
	StartDate   string    `json:"start_date" validate:"date"`
	DueDate     string    `json:"due_date" validate:"date"`
	Budget      float64   `json:"budget" validate:"min=0,max=999999999999"`
	Rate        float64   `json:"rate" validate:"min=0,max=999999999"`
	Description string    `json:"description" validate:"max=5000"`
	Acceptance  string    `json:"acceptance" validate:"max=5000"`
	Version     int       `json:"version"`
}

func (s *State) SaveProject(id *uuid.UUID, in ProjectInput) error {
	if err := s.requireManager(); err != nil {
		return err
	}
	trim(&in.Code, &in.Name)
	if in.Code == "" || in.Name == "" {
		return apperror.Field("name", "Name and code are required.")
	}
	if err := requireDates(in.StartDate, in.DueDate); err != nil {
		return err
	}
	if s.user(in.OwnerID) == nil {
		return apperror.Field("owner_id", "Select a team member.")
	}
	p, action := &Project{ID: database.NewID(), Version: 1}, "Project created"
	if id != nil {
		if p = s.Projects.Get(*id); p == nil {
			return apperror.NotFound("Project")
		}
		if p.Version != in.Version {
			return apperror.Stale()
		}
		action = "Project updated"
		p.Version++
	}
	if in.Phase == "Closed" && (slices.ContainsFunc(s.Tasks.Rows, func(t *Task) bool { return t.ProjectID == p.ID && t.Status != "Done" }) ||
		slices.ContainsFunc(s.Risks.Rows, func(r *Risk) bool { return r.ProjectID == p.ID && r.Status != "Closed" }) ||
		slices.ContainsFunc(s.Changes.Rows, func(c *Change) bool { return c.ProjectID == p.ID && c.Status != "Closed" && c.Status != "Rejected" })) {
		return rule("Complete all tasks, close risks and resolve changes before project closure.")
	}
	p.Code, p.Name, p.OwnerID, p.Customer, p.Phase = in.Code, in.Name, in.OwnerID, in.Customer, in.Phase
	p.StartDate, p.DueDate, p.Budget, p.Rate = in.StartDate, in.DueDate, in.Budget, in.Rate
	p.Description, p.Acceptance = in.Description, in.Acceptance
	if id == nil {
		s.Projects.Add(p)
	}
	s.log(action, p.Code)
	return nil
}

func (s *State) DeleteProject(id uuid.UUID) error {
	if err := s.requireManager(); err != nil {
		return err
	}
	p := s.Projects.Get(id)
	if p == nil {
		return apperror.NotFound("Project")
	}
	if slices.ContainsFunc(s.Tasks.Rows, func(t *Task) bool { return t.ProjectID == id }) ||
		slices.ContainsFunc(s.Items.Rows, func(i *Item) bool { return i.ProjectID == id }) {
		return rule("Remove linked tasks and items before deleting the project.")
	}
	// Chat history, schedules and registers are kept: the foreign keys refuse the delete.
	s.Projects.Remove(id)
	s.log("Deleted project", p.Code)
	return nil
}

type ItemInput struct {
	Code      string      `json:"code" validate:"required,max=60"`
	Name      string      `json:"name" validate:"required,max=200"`
	ProjectID uuid.UUID   `json:"project_id" validate:"required"`
	ParentID  *uuid.UUID  `json:"parent_id"`
	Type      string      `json:"type" validate:"oneof=Part Assembly"`
	Qty       float64     `json:"qty" validate:"gt=0"`
	Unit      string      `json:"unit" validate:"required,max=20"`
	Rev       string      `json:"rev" validate:"required,max=20"`
	Status    string      `json:"status" validate:"oneof=Draft 'In design' Review Released"`
	Details   ItemDetails `json:"details"`
	Version   int         `json:"version"`
}

// SaveItem keeps the product structure consistent with released and reviewed work.
func (s *State) SaveItem(id *uuid.UUID, in ItemInput) error {
	if err := s.requireManager(); err != nil {
		return err
	}
	trim(&in.Code, &in.Name, &in.Rev)
	if _, err := s.project(in.ProjectID); err != nil {
		return err
	}
	var i *Item
	var old Item
	if id == nil {
		i = &Item{ID: database.NewID(), Version: 1}
	} else {
		if i = s.Items.Get(*id); i == nil {
			return apperror.NotFound("Item")
		}
		if i.Version != in.Version {
			return apperror.Stale()
		}
		old = *i
	}
	n := *i
	n.Code, n.Name, n.ProjectID, n.ParentID, n.Type = in.Code, in.Name, in.ProjectID, in.ParentID, in.Type
	n.Qty, n.Unit, n.Rev, n.Status, n.Details = in.Qty, in.Unit, in.Rev, in.Status, in.Details

	children := s.descendants(n.ID)
	ancestorReleased := func() bool {
		return slices.ContainsFunc(s.Items.Rows, func(x *Item) bool {
			return x.Status == "Released" && slices.Contains(s.descendants(x.ID), n.ID)
		})
	}
	if n.ParentID != nil {
		parent := s.Items.Get(*n.ParentID)
		if parent == nil || parent.Type != "Assembly" || parent.ID == n.ID || slices.Contains(children, parent.ID) {
			return apperror.Field("parent_id", "Choose a valid parent assembly.")
		}
		if parent.Status == "Released" {
			return rule("Reopen the parent assembly before changing its structure.")
		}
		if parent.ProjectID != n.ProjectID {
			return apperror.Field("parent_id", "Parent assembly must belong to the same project.")
		}
	}
	var linked []*Task
	for _, t := range s.Tasks.Rows {
		if t.ItemID != nil && *t.ItemID == n.ID {
			linked = append(linked, t)
		}
	}
	if ancestorReleased() {
		return rule("Reopen released ancestor assemblies before editing this item.")
	}
	if n.Type == "Part" && slices.ContainsFunc(s.Items.Rows, func(x *Item) bool { return x.ParentID != nil && *x.ParentID == n.ID }) {
		return rule("An item with children must remain an assembly.")
	}
	if id != nil {
		if n.ProjectID != old.ProjectID && (len(linked) > 0 || len(children) > 0) {
			return rule("Cannot move an item with tasks or child items to a different project.")
		}
		a, b := n.Details, old.Details
		spec := n.Name != old.Name || !sameID(n.ParentID, old.ParentID) || n.Qty != old.Qty || a.Material != b.Material ||
			a.Drawing != b.Drawing || a.Process != b.Process || a.Tolerance != b.Tolerance || a.Finish != b.Finish || a.Inspection != b.Inspection
		if n.Rev == old.Rev && spec && slices.ContainsFunc(linked, func(t *Task) bool { return t.Status == "Done" || t.ApprovedRev != "" }) {
			return rule("Increase the item revision before changing reviewed engineering specifications.")
		}
		if old.Status == "Released" && n.Status == "Released" && !reflect.DeepEqual(n, old) {
			return rule("Set this item to In design before changing a released item.")
		}
	}
	if n.Status == "Released" && old.Status != "Released" {
		if slices.ContainsFunc(s.Changes.Rows, func(c *Change) bool {
			return c.ItemID == n.ID && (c.Status == "Submitted" || c.Status == "Approved" || c.Status == "Implementing")
		}) {
			return rule("Close active engineering changes before releasing this item.")
		}
		if len(linked) == 0 || slices.ContainsFunc(linked, func(t *Task) bool { return t.Status != "Done" }) {
			return rule("Complete at least one linked task and all other linked tasks before release.")
		}
		if slices.ContainsFunc(s.Items.Rows, func(x *Item) bool { return slices.Contains(children, x.ID) && x.Status != "Released" }) {
			return rule("Release every child item first.")
		}
	}
	if id != nil && n.Rev != old.Rev {
		for _, t := range s.Tasks.Rows {
			downstream := slices.ContainsFunc(linked, func(l *Task) bool { return slices.Contains(t.Deps, l.ID) })
			if downstream && t.Status != "Backlog" && t.Status != "Blocked" {
				return rule("Move downstream dependent tasks to Backlog or Blocked before revising this item.")
			}
		}
		if n.Status == "Released" {
			return rule("Review the changed revision and complete its tasks before release.")
		}
		for _, t := range linked {
			s.invalidate(t)
			t.Rev = n.Rev
			s.history(t, s.P.Name, "Item revision changed to "+n.Rev+"; review reset")
		}
	}
	action := "Item created"
	if id != nil {
		action = "Item updated"
		n.Version++
	}
	*i = n
	if id == nil {
		s.Items.Add(i)
	}
	s.log(action, strings.ToUpper(i.Code))
	return nil
}

func (s *State) DeleteItem(id uuid.UUID) error {
	if err := s.requireManager(); err != nil {
		return err
	}
	i := s.Items.Get(id)
	if i == nil {
		return apperror.NotFound("Item")
	}
	if i.Status == "Released" || slices.ContainsFunc(s.Items.Rows, func(x *Item) bool { return x.ParentID != nil && *x.ParentID == id }) ||
		slices.ContainsFunc(s.Tasks.Rows, func(t *Task) bool { return t.ItemID != nil && *t.ItemID == id }) {
		return rule("Released or linked items cannot be deleted.")
	}
	s.Items.Remove(id)
	s.log("Deleted item", i.Code)
	return nil
}
