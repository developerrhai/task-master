package work

import (
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/rhai/taskmanager/backend/internal/apperror"
	"github.com/rhai/taskmanager/backend/internal/database"
)

// find returns the row being edited, or a new one when id is nil.
func find[T any](t *Table[T], id *uuid.UUID, what string, fresh *T) (*T, error) {
	if id == nil {
		return fresh, nil
	}
	if r := t.Get(*id); r != nil {
		return r, nil
	}
	return nil, apperror.NotFound(what)
}

// register checks the fields every register shares.
func (s *State) register(projectID, ownerID uuid.UUID, title *string, taskID, itemID *uuid.UUID) error {
	if err := s.requireManager(); err != nil {
		return err
	}
	trim(title)
	if *title == "" {
		return apperror.Field("title", "A title is required.")
	}
	if _, err := s.project(projectID); err != nil {
		return err
	}
	if s.user(ownerID) == nil {
		return apperror.Field("owner_id", "Select a team member.")
	}
	if taskID != nil {
		if t := s.Tasks.Get(*taskID); t == nil || t.ProjectID != projectID {
			return apperror.Field("task_id", "The linked task must belong to this project.")
		}
	}
	if itemID != nil {
		if i := s.Items.Get(*itemID); i == nil || i.ProjectID != projectID {
			return apperror.Field("item_id", "The linked item must belong to this project.")
		}
	}
	return nil
}

func verb(id *uuid.UUID) string {
	if id == nil {
		return "Created "
	}
	return "Updated "
}

type MilestoneInput struct {
	Title     string      `json:"title" validate:"required,max=200"`
	ProjectID uuid.UUID   `json:"project_id" validate:"required"`
	OwnerID   uuid.UUID   `json:"owner_id" validate:"required"`
	DueDate   string      `json:"due_date" validate:"date"`
	Stage     string      `json:"stage" validate:"max=40"`
	Status    string      `json:"status" validate:"oneof=Planned 'In progress' Complete"`
	TaskIDs   []uuid.UUID `json:"task_ids" validate:"max=200"`
	Criteria  string      `json:"criteria" validate:"max=5000"`
}

func (s *State) SaveMilestone(id *uuid.UUID, in MilestoneInput) error {
	if err := s.register(in.ProjectID, in.OwnerID, &in.Title, nil, nil); err != nil {
		return err
	}
	m, err := find(&s.Milestones, id, "Milestone", &Milestone{ID: database.NewID()})
	if err != nil {
		return err
	}
	for _, t := range in.TaskIDs {
		if x := s.Tasks.Get(t); x == nil || x.ProjectID != in.ProjectID {
			return apperror.Field("task_ids", "Milestone tasks must belong to its project.")
		}
	}
	if in.Status == "Complete" {
		open := slices.ContainsFunc(in.TaskIDs, func(t uuid.UUID) bool { return s.Tasks.Get(t).Status != "Done" })
		if len(in.TaskIDs) == 0 || open {
			return rule("Link at least one task and complete all milestone tasks first.")
		}
		m.SignedBy = s.P.Name
	}
	m.Title, m.ProjectID, m.OwnerID, m.DueDate, m.Stage, m.Status, m.TaskIDs, m.Criteria =
		in.Title, in.ProjectID, in.OwnerID, in.DueDate, in.Stage, in.Status, in.TaskIDs, in.Criteria
	if id == nil {
		s.Milestones.Add(m)
	}
	s.log(verb(id)+"milestones", m.Title)
	return nil
}

type RiskInput struct {
	Title       string     `json:"title" validate:"required,max=200"`
	ProjectID   uuid.UUID  `json:"project_id" validate:"required"`
	OwnerID     uuid.UUID  `json:"owner_id" validate:"required"`
	DueDate     string     `json:"due_date" validate:"date"`
	TaskID      *uuid.UUID `json:"task_id"`
	Category    string     `json:"category" validate:"oneof=Design Manufacturing Quality Schedule Supplier Safety"`
	Probability int        `json:"probability" validate:"min=1,max=5"`
	Impact      int        `json:"impact" validate:"min=1,max=5"`
	Blocking    bool       `json:"blocking"`
	Status      string     `json:"status" validate:"oneof=Open Mitigating Closed"`
	Description string     `json:"description" validate:"max=5000"`
	Mitigation  string     `json:"mitigation" validate:"max=5000"`
}

func (s *State) SaveRisk(id *uuid.UUID, in RiskInput) error {
	if err := s.register(in.ProjectID, in.OwnerID, &in.Title, in.TaskID, nil); err != nil {
		return err
	}
	r, err := find(&s.Risks, id, "Risk", &Risk{ID: database.NewID()})
	if err != nil {
		return err
	}
	if in.Status == "Closed" && strings.TrimSpace(in.Mitigation) == "" {
		return apperror.Field("mitigation", "Add mitigation / closure evidence.")
	}
	if in.Blocking && in.Status != "Closed" && slices.ContainsFunc(s.Tasks.Rows, func(t *Task) bool {
		return t.ProjectID == in.ProjectID && (in.TaskID == nil || t.ID == *in.TaskID) && t.Status == "Done"
	}) {
		return rule("Reopen affected completed tasks before introducing a blocking risk.")
	}
	r.Title, r.ProjectID, r.OwnerID, r.DueDate, r.TaskID, r.Category = in.Title, in.ProjectID, in.OwnerID, in.DueDate, in.TaskID, in.Category
	r.Probability, r.Impact, r.Blocking, r.Status, r.Description, r.Mitigation = in.Probability, in.Impact, in.Blocking, in.Status, in.Description, in.Mitigation
	if id == nil {
		s.Risks.Add(r)
	}
	s.log(verb(id)+"risks", r.Title)
	return nil
}

type ChangeInput struct {
	Title      string    `json:"title" validate:"required,max=200"`
	ProjectID  uuid.UUID `json:"project_id" validate:"required"`
	OwnerID    uuid.UUID `json:"owner_id" validate:"required"`
	ItemID     uuid.UUID `json:"item_id" validate:"required"`
	DueDate    string    `json:"due_date" validate:"date"`
	FromRev    string    `json:"from_rev" validate:"required,max=20"`
	ToRev      string    `json:"to_rev" validate:"required,max=20"`
	Priority   string    `json:"priority" validate:"oneof=Low Medium High Critical"`
	Cost       float64   `json:"cost" validate:"min=0,max=999999999999"`
	Days       int       `json:"days" validate:"min=0,max=3650"`
	Reason     string    `json:"reason" validate:"required,max=5000"`
	ImpactText string    `json:"impact_text" validate:"max=5000"`
	Evidence   string    `json:"evidence" validate:"max=5000"`
}

func (s *State) SaveChange(id *uuid.UUID, in ChangeInput) error {
	if err := s.register(in.ProjectID, in.OwnerID, &in.Title, nil, &in.ItemID); err != nil {
		return err
	}
	trim(&in.FromRev, &in.ToRev, &in.Reason)
	if in.Reason == "" {
		return apperror.Field("reason", "Explain why this change is needed.")
	}
	if in.FromRev == in.ToRev {
		return apperror.Field("to_rev", "Proposed revision must differ from the current revision.")
	}
	c, err := find(&s.Changes, id, "Change request", &Change{ID: database.NewID(), Status: "Draft"})
	if err != nil {
		return err
	}
	if slices.Contains([]string{"Approved", "Implementing", "Closed"}, c.Status) &&
		(c.ProjectID != in.ProjectID || c.ItemID != in.ItemID || c.Title != in.Title || c.FromRev != in.FromRev ||
			c.ToRev != in.ToRev || c.Reason != in.Reason || c.ImpactText != in.ImpactText || c.Cost != in.Cost || c.Days != in.Days) {
		return rule("Approved scope is locked. Create a new change request for scope revisions.")
	}
	if c.Status == "Rejected" {
		c.Status = "Draft"
	}
	c.Title, c.ProjectID, c.OwnerID, c.ItemID, c.DueDate, c.FromRev, c.ToRev = in.Title, in.ProjectID, in.OwnerID, in.ItemID, in.DueDate, in.FromRev, in.ToRev
	c.Priority, c.Cost, c.Days, c.Reason, c.ImpactText, c.Evidence = in.Priority, in.Cost, in.Days, in.Reason, in.ImpactText, in.Evidence
	if id == nil {
		s.Changes.Add(c)
	}
	s.log(verb(id)+"changes", c.Title)
	return nil
}

type DecisionInput struct {
	Action string `json:"action" validate:"oneof=submit approve reject implement close"`
}

// DecideChange: Draft → Submitted → Approved → Implementing → Closed.
func (s *State) DecideChange(id uuid.UUID, in DecisionInput) error {
	c := s.Changes.Get(id)
	if c == nil {
		return apperror.NotFound("Change request")
	}
	item := s.Items.Get(c.ItemID)
	switch in.Action {
	case "submit":
		if !s.manager() && c.OwnerID != s.P.UserID {
			return denied("Only the owner or a manager may submit this request.")
		}
		if c.Status != "Draft" {
			return rule("Only draft requests can be submitted.")
		}
		if item == nil || item.Rev != c.FromRev {
			return rule("Current item revision differs. Update the change request first.")
		}
		c.Status = "Submitted"
	case "approve", "reject":
		if c.Status != "Submitted" {
			return rule("Submit the request for approval first.")
		}
		if !s.manager() || c.OwnerID == s.P.UserID {
			return denied("A different manager must review this request.")
		}
		c.Status, c.DecidedBy = "Rejected", s.P.Name
		if in.Action == "approve" {
			c.Status = "Approved"
		}
	case "implement":
		if !s.manager() && c.OwnerID != s.P.UserID {
			return denied("Only the owner or a manager may start implementation.")
		}
		if c.Status != "Approved" {
			return rule("Approve the request before implementation.")
		}
		c.Status = "Implementing"
	case "close":
		if c.Status != "Implementing" {
			return rule("Start implementation before closing.")
		}
		if !s.manager() {
			return denied("A manager must verify the change.")
		}
		if item == nil || item.Rev != c.ToRev {
			return rule("Update the item to the proposed revision first.")
		}
		if strings.TrimSpace(c.Evidence) == "" {
			return rule("Edit the change request and add implementation evidence.")
		}
		affected := 0
		for _, t := range s.Tasks.Rows {
			if t.ItemID != nil && *t.ItemID == c.ItemID {
				affected++
				if t.Status != "Done" {
					return rule("Complete all affected item tasks first.")
				}
			}
		}
		if affected == 0 {
			return rule("Complete all affected item tasks first.")
		}
		c.Status = "Closed"
	}
	s.log("Change "+in.Action, c.Title)
	return nil
}

type DocumentInput struct {
	Title     string     `json:"title" validate:"required,max=200"`
	ProjectID uuid.UUID  `json:"project_id" validate:"required"`
	OwnerID   uuid.UUID  `json:"owner_id" validate:"required"`
	ItemID    *uuid.UUID `json:"item_id"`
	TaskID    *uuid.UUID `json:"task_id"`
	Type      string     `json:"type" validate:"required,max=60"`
	Number    string     `json:"number" validate:"required,max=60"`
	Rev       string     `json:"rev" validate:"required,max=20"`
	URL       string     `json:"url" validate:"required,max=1000"`
	Status    string     `json:"status" validate:"oneof=Draft Review Approved Obsolete"`
	Notes     string     `json:"notes" validate:"max=5000"`
}

func (s *State) SaveDocument(id *uuid.UUID, in DocumentInput) error {
	if err := s.register(in.ProjectID, in.OwnerID, &in.Title, in.TaskID, in.ItemID); err != nil {
		return err
	}
	d, err := find(&s.Documents, id, "Document", &Document{ID: database.NewID()})
	if err != nil {
		return err
	}
	if !strings.HasPrefix(strings.ToLower(in.URL), "https://") {
		return apperror.Field("url", "Use a valid HTTPS document URL.")
	}
	if in.Status == "Approved" {
		if strings.TrimSpace(in.Notes) == "" {
			return apperror.Field("notes", "Enter review evidence before approving.")
		}
		d.ReviewedBy = s.P.Name
	}
	d.Title, d.ProjectID, d.OwnerID, d.ItemID, d.TaskID, d.Type = in.Title, in.ProjectID, in.OwnerID, in.ItemID, in.TaskID, in.Type
	d.Number, d.Rev, d.URL, d.Status, d.Notes = in.Number, in.Rev, in.URL, in.Status, in.Notes
	if id == nil {
		s.Documents.Add(d)
	}
	s.log(verb(id)+"documents", d.Title)
	return nil
}
