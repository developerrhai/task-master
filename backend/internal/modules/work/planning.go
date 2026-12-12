package work

import (
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/rhai/taskmanager/backend/internal/apperror"
	"github.com/rhai/taskmanager/backend/internal/database"
)

// spec describes a task created by planning tools (template, import, schedule, workflow).
type spec struct {
	Title, Type, Priority, StartDate, DueDate, Description, Acceptance, Stage, Discipline, Tags string
	ProjectID, OwnerID                                                                          uuid.UUID
	ReviewerID, ItemID                                                                          *uuid.UUID
	Estimate                                                                                    float64
	Approval                                                                                    bool
	Checks                                                                                      []string
}

func (t *Template) spec() spec {
	return spec{Type: t.Type, Estimate: t.Estimate, Approval: t.Approval, Description: t.Description,
		Acceptance: t.Acceptance, Checks: t.Checks}
}

func (s *State) newTask(x spec, origin string) *Task {
	t := &Task{ID: database.NewID(), Code: s.nextCode(), Title: x.Title, ProjectID: x.ProjectID, ItemID: x.ItemID, Type: x.Type,
		OwnerID: x.OwnerID, ReviewerID: x.ReviewerID, Status: "Backlog", Priority: x.Priority, StartDate: x.StartDate,
		DueDate: x.DueDate, BaselineDue: x.DueDate, Estimate: x.Estimate, Rev: "A", Approval: x.Approval, Stage: x.Stage,
		Discipline: x.Discipline, Tags: x.Tags, Description: x.Description, Acceptance: x.Acceptance, Deps: []uuid.UUID{}, Checks: []Check{}}
	if t.Type == "" {
		t.Type = "General"
	}
	if t.Priority == "" {
		t.Priority = "Medium"
	}
	if t.Stage == "" {
		t.Stage = "Requirements"
	}
	if i := s.item(x.ItemID); i != nil {
		t.Rev = i.Rev
	}
	for _, c := range x.Checks {
		t.Checks = append(t.Checks, Check{Text: c})
	}
	s.Tasks.Add(t)
	s.history(t, s.P.Name, origin)
	return t
}

func (s *State) requirePlanning(x spec) error {
	p, err := s.project(x.ProjectID)
	if err != nil {
		return err
	}
	if p.Phase == "Closed" {
		return apperror.Field("project_id", "Select an open project.")
	}
	if !s.activeUser(x.OwnerID) {
		return apperror.Field("owner_id", "Choose an active task owner.")
	}
	if x.Approval && (x.ReviewerID == nil || *x.ReviewerID == x.OwnerID || !s.activeUser(*x.ReviewerID)) {
		return apperror.Field("reviewer_id", "Choose an active reviewer different from the owner.")
	}
	if x.Estimate < 0 {
		return apperror.Field("estimate", "Enter non-negative estimated hours.")
	}
	return requireDates(x.StartDate, x.DueDate)
}

type FromTemplateInput struct {
	TemplateID  *uuid.UUID `json:"template_id"`
	DuplicateID *uuid.UUID `json:"duplicate_id"`
	Title       string     `json:"title" validate:"max=200"`
	ProjectID   uuid.UUID  `json:"project_id" validate:"required"`
	OwnerID     uuid.UUID  `json:"owner_id" validate:"required"`
	ReviewerID  *uuid.UUID `json:"reviewer_id"`
	StartDate   string     `json:"start_date" validate:"date"`
}

// CreateFromTemplate creates new work from a template or by duplicating a task.
func (s *State) CreateFromTemplate(in FromTemplateInput) error {
	if err := s.requireManager(); err != nil {
		return err
	}
	var x spec
	var duration int
	var origin, action, title string
	switch {
	case in.DuplicateID != nil:
		src, err := s.task(*in.DuplicateID)
		if err != nil {
			return err
		}
		x = spec{Type: src.Type, Estimate: src.Estimate, Approval: src.Approval, Description: src.Description, Acceptance: src.Acceptance,
			Priority: src.Priority, Stage: src.Stage, Discipline: src.Discipline, Tags: src.Tags}
		for _, c := range src.Checks {
			x.Checks = append(x.Checks, c.Text)
		}
		if x.Type != "General" && x.Type != "Design" {
			x.Type = "Design"
		}
		duration = daysBetween(src.StartDate, src.DueDate) + 1
		origin, action, title = "Duplicated from "+src.Code, "Task duplicated", src.Title+" — copy"
	case in.TemplateID != nil && s.Templates.Get(*in.TemplateID) != nil:
		tpl := s.Templates.Get(*in.TemplateID)
		x, duration = tpl.spec(), tpl.Duration
		origin, action, title = "Created from template "+tpl.Name, "Task created from template", tpl.Name
	default:
		return apperror.Field("template_id", "Template no longer exists.")
	}
	x.Title = strings.TrimSpace(in.Title)
	if x.Title == "" {
		x.Title = title
	}
	x.ProjectID, x.OwnerID, x.ReviewerID, x.StartDate = in.ProjectID, in.OwnerID, in.ReviewerID, in.StartDate
	x.DueDate = addDays(in.StartDate, max(1, duration)-1)
	if err := s.requirePlanning(x); err != nil {
		return err
	}
	s.log(action, s.newTask(x, origin).Code)
	return nil
}

type BulkInput struct {
	IDs      []uuid.UUID `json:"ids" validate:"required,min=1,max=500"`
	OwnerID  *uuid.UUID  `json:"owner_id"`
	Priority string      `json:"priority" validate:"omitempty,oneof=Low Medium High Critical"`
	Status   string      `json:"status" validate:"omitempty,oneof=Backlog Blocked"`
	Shift    int         `json:"shift" validate:"min=-365,max=365"`
	Reason   string      `json:"reason" validate:"required,max=1000"`
}

// Bulk validates every selected task before changing any of them.
func (s *State) Bulk(in BulkInput) error {
	if err := s.requireManager(); err != nil {
		return err
	}
	if in.OwnerID == nil && in.Priority == "" && in.Status == "" && in.Shift == 0 {
		return rule("Select a change to apply.")
	}
	if in.OwnerID != nil && !s.activeUser(*in.OwnerID) {
		return apperror.Field("owner_id", "Choose an active owner.")
	}
	var codes []string
	for _, id := range in.IDs {
		t, err := s.task(id)
		if err != nil {
			return err
		}
		if t.Status == "Done" || s.closed(t.ProjectID) || s.released(t.ItemID) {
			return rule("%s is completed, released or in a closed project.", t.Code)
		}
		if s.timerOn(t.ID) != nil && (in.OwnerID != nil || in.Status != "") {
			return rule("Stop the active timer before reassigning %s.", t.Code)
		}
		if in.OwnerID != nil && t.Approval && t.ReviewerID != nil && *t.ReviewerID == *in.OwnerID {
			return rule("%s: the reviewer cannot become the task owner. Choose another reviewer first.", t.Code)
		}
		if in.OwnerID != nil {
			t.OwnerID = *in.OwnerID
			s.invalidate(t)
		}
		if in.Priority != "" {
			t.Priority = in.Priority
		}
		if in.Shift != 0 {
			t.StartDate, t.DueDate = addDays(t.StartDate, in.Shift), addDays(t.DueDate, in.Shift)
		}
		if in.Status != "" {
			t.Status, t.Blocker = in.Status, ""
			s.invalidate(t)
			if in.Status == "Blocked" {
				t.Blocker = in.Reason
			}
		}
		s.history(t, s.P.Name, "Bulk planning update: "+in.Reason)
		codes = append(codes, t.Code)
	}
	s.log("Bulk task update", strings.Join(codes, ", "))
	return nil
}

type ImportRow struct {
	Title       string  `json:"title" validate:"required,max=200"`
	ProjectCode string  `json:"project_code" validate:"required"`
	Owner       string  `json:"owner" validate:"required"`
	Reviewer    string  `json:"reviewer"`
	Start       string  `json:"start"`
	Due         string  `json:"due"`
	Estimate    float64 `json:"estimate"`
	Priority    string  `json:"priority"`
	Description string  `json:"description" validate:"max=5000"`
}

type ImportInput struct {
	FileName string      `json:"file_name" validate:"max=200"`
	Rows     []ImportRow `json:"rows" validate:"required,min=1,max=500,dive"`
}

func (s *State) userByName(name string) *uuid.UUID {
	name = strings.TrimSpace(name)
	for _, u := range s.Users {
		if strings.EqualFold(u.Name, name) || strings.EqualFold(u.Email, name) {
			return &u.ID
		}
	}
	return nil
}

// Import adds CSV rows. Any invalid row rejects the whole file.
func (s *State) Import(in ImportInput) error {
	if err := s.requireManager(); err != nil {
		return err
	}
	for n, r := range in.Rows {
		fail := func(msg string) error { return rule("Row %d: %s", n+2, msg) }
		x := spec{Title: strings.TrimSpace(r.Title), StartDate: r.Start, DueDate: r.Due, Estimate: r.Estimate, Priority: r.Priority,
			Description: r.Description, Type: "General", Approval: true, ReviewerID: s.userByName(r.Reviewer)}
		if x.Priority == "" {
			x.Priority = "Medium"
		}
		if !slices.Contains([]string{"Low", "Medium", "High", "Critical"}, x.Priority) || x.Title == "" {
			return fail("title or priority is invalid.")
		}
		for _, p := range s.Projects.Rows {
			if strings.EqualFold(p.Code, r.ProjectCode) {
				x.ProjectID = p.ID
			}
		}
		if owner := s.userByName(r.Owner); owner != nil {
			x.OwnerID = *owner
		}
		if err := s.requirePlanning(x); err != nil {
			return fail(messageOf(err))
		}
		s.newTask(x, "Imported from CSV "+in.FileName)
	}
	s.log("CSV tasks imported", fmt.Sprintf("%d tasks from %s", len(in.Rows), in.FileName))
	return nil
}

type WorkflowInput struct {
	OwnerID    uuid.UUID  `json:"owner_id" validate:"required"`
	ReviewerID uuid.UUID  `json:"reviewer_id" validate:"required"`
	StartDate  string     `json:"start_date" validate:"date"`
	Workflow   string     `json:"workflow" validate:"oneof='Design development' 'Part qualification' 'Assembly verification'"`
	ItemID     *uuid.UUID `json:"item_id"`
}

var workflows = map[string][]string{
	"Design development":    {"Requirements and acceptance criteria", "Concept and design calculations", "Detailed CAD and drawing", "Design verification and review"},
	"Part qualification":    {"Material and specification review", "Part model and drawing", "DFM and tolerance review", "First-article validation"},
	"Assembly verification": {"Assembly sequence and BOM review", "Fit and interference verification", "Assembly test and validation", "Final release review"},
}

var phases = []string{"Requirements", "Concept design", "Detailed design", "Validation", "Release", "Closed"}

// GenerateWorkflow creates four linked tasks, three days each.
func (s *State) GenerateWorkflow(projectID uuid.UUID, in WorkflowInput) error {
	if err := s.requireManager(); err != nil {
		return err
	}
	if in.OwnerID == in.ReviewerID {
		return apperror.Field("reviewer_id", "Choose a reviewer other than the task owner.")
	}
	item, kind := s.item(in.ItemID), "Design"
	if in.Workflow != "Design development" {
		kind = map[string]string{"Part qualification": "Part", "Assembly verification": "Assembly"}[in.Workflow]
		if item == nil || item.Type != kind || item.ProjectID != projectID {
			return apperror.Field("item_id", "Choose a matching part / assembly.")
		}
	}
	if in.ItemID != nil && (item == nil || item.ProjectID != projectID) {
		return apperror.Field("item_id", "The linked item must belong to this project.")
	}
	if s.released(in.ItemID) {
		return rule("Reopen the item before adding work.")
	}
	previous := []uuid.UUID{}
	for n, title := range workflows[in.Workflow] {
		start := addDays(in.StartDate, n*3)
		x := spec{Title: title, ProjectID: projectID, ItemID: in.ItemID, Type: kind, OwnerID: in.OwnerID, ReviewerID: &in.ReviewerID,
			StartDate: start, DueDate: addDays(start, 2), Estimate: 8, Approval: true, Stage: phases[min(n+1, 4)],
			Description: "Complete and independently review: " + title, Acceptance: "Documented evidence reviewed and approved.",
			Checks: []string{"Deliverable prepared", "Acceptance criteria verified"}}
		if err := s.requirePlanning(x); err != nil {
			return err
		}
		t := s.newTask(x, "Created from "+in.Workflow+" workflow")
		t.Deps = previous
		previous = []uuid.UUID{t.ID}
	}
	s.log("Generated workflow", s.Projects.Get(projectID).Code)
	return nil
}

type TemplateInput struct {
	Name        string   `json:"name" validate:"required,max=200"`
	Type        string   `json:"type" validate:"oneof=General Design"`
	Estimate    float64  `json:"estimate" validate:"min=0,max=100000"`
	Duration    int      `json:"duration" validate:"min=1,max=365"`
	Approval    bool     `json:"approval"`
	Description string   `json:"description" validate:"max=5000"`
	Acceptance  string   `json:"acceptance" validate:"max=5000"`
	Checks      []string `json:"checks" validate:"max=100,dive,max=300"`
}

func (s *State) AddTemplate(in TemplateInput) error {
	if err := s.requireManager(); err != nil {
		return err
	}
	checks := []string{}
	for _, c := range in.Checks {
		if c = strings.TrimSpace(c); c != "" {
			checks = append(checks, c)
		}
	}
	s.Templates.Add(&Template{ID: database.NewID(), Name: strings.TrimSpace(in.Name), Type: in.Type, Estimate: in.Estimate,
		Duration: in.Duration, Approval: in.Approval, Description: in.Description, Acceptance: in.Acceptance, Checks: checks})
	s.log("Task template created", in.Name)
	return nil
}

type RecurringInput struct {
	Name         string     `json:"name" validate:"required,max=200"`
	TemplateID   uuid.UUID  `json:"template_id" validate:"required"`
	ProjectID    uuid.UUID  `json:"project_id" validate:"required"`
	OwnerID      uuid.UUID  `json:"owner_id" validate:"required"`
	ReviewerID   *uuid.UUID `json:"reviewer_id"`
	NextDate     string     `json:"next_date" validate:"date"`
	IntervalDays int        `json:"interval_days" validate:"min=1,max=365"`
	AllowOverlap bool       `json:"allow_overlap"`
}

func (s *State) AddRecurring(in RecurringInput) error {
	if err := s.requireManager(); err != nil {
		return err
	}
	tpl := s.Templates.Get(in.TemplateID)
	if tpl == nil {
		return apperror.Field("template_id", "Select a template.")
	}
	x := tpl.spec()
	x.ProjectID, x.OwnerID, x.ReviewerID, x.StartDate, x.DueDate = in.ProjectID, in.OwnerID, in.ReviewerID, in.NextDate, addDays(in.NextDate, tpl.Duration-1)
	if err := s.requirePlanning(x); err != nil {
		return err
	}
	s.Recurring.Add(&Recurring{ID: database.NewID(), Name: strings.TrimSpace(in.Name), TemplateID: in.TemplateID, ProjectID: in.ProjectID,
		OwnerID: in.OwnerID, ReviewerID: in.ReviewerID, NextDate: in.NextDate, IntervalDays: in.IntervalDays, AllowOverlap: in.AllowOverlap, Active: true})
	s.log("Recurring schedule created", in.Name)
	return nil
}

func (s *State) ToggleRecurring(id uuid.UUID) error {
	if err := s.requireManager(); err != nil {
		return err
	}
	r := s.Recurring.Get(id)
	if r == nil {
		return apperror.NotFound("Schedule")
	}
	r.Active = !r.Active
	action := "Recurring schedule paused"
	if r.Active {
		action = "Recurring schedule resumed"
	}
	s.log(action, r.Name)
	return nil
}

type ViewInput struct {
	Name   string     `json:"name" validate:"required,max=100"`
	Config ViewConfig `json:"config"`
}

func (s *State) AddView(in ViewInput) error {
	if slices.ContainsFunc(s.Views.Rows, func(v *SavedView) bool { return v.UserID == s.P.UserID && strings.EqualFold(v.Name, in.Name) }) {
		return apperror.Field("name", "Choose a unique view name.")
	}
	s.Views.Add(&SavedView{ID: database.NewID(), UserID: s.P.UserID, Name: strings.TrimSpace(in.Name), Config: in.Config})
	return nil
}
