package work

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/rhai/taskmanager/backend/internal/database"
)

// LoadDemo fills an EMPTY workspace with 5 projects and 50 linked tasks for demonstrations.
func (s *State) LoadDemo() error {
	if err := s.requireManager(); err != nil {
		return err
	}
	if len(s.Projects.Rows) > 0 || len(s.Tasks.Rows) > 0 {
		return rule("Demo data can be loaded only into an empty workspace. Your records have not been changed.")
	}
	// As in the prototype: a manager runs the projects and an engineer does the work.
	admin, lead, leadName := s.P.UserID, s.P.UserID, s.P.Name
	for _, u := range s.Users {
		if u.Status == "Active" && u.Role == "manager" && lead == admin {
			lead, leadName = u.ID, u.Name
		}
	}
	var worker *uuid.UUID
	for _, u := range s.Users {
		if u.Status == "Active" && u.ID != lead && u.ID != admin && (worker == nil || u.Role == "engineer") {
			worker = &u.ID
		}
	}
	if worker == nil {
		return rule("Add at least one more team member first: demo tasks need an owner and a separate reviewer.")
	}
	labels := []string{"Concept & requirement review", "Design calculations", "CAD model development", "Detailed drawing", "Tolerance & DFM review",
		"Part manufacturing follow-up", "Assembly fit verification", "Quality inspection", "Customer acceptance", "Release & handover"}
	names := []string{"Fixture development", "Conveyor assembly", "EV battery enclosure", "Inspection gauge", "Control panel installation"}
	current := []string{"Review", "In progress", "Blocked", "In progress", "Backlog"}
	day := func(n int) string { return addDays(s.Today, n) }
	ago := func(days int) *time.Time { t := s.Now.AddDate(0, 0, -days); return &t }

	for p, name := range names {
		project := &Project{ID: database.NewID(), Code: fmt.Sprintf("PRJ-%03d", p+1), Name: name + " — DEMO", OwnerID: lead,
			Customer: fmt.Sprintf("Demo customer %d", p+1), StartDate: day(-12 + p), DueDate: day(18 + p), Phase: "Detailed design",
			Budget: float64(80000 + p*15000), Rate: 750, Description: "Demonstration project with ten sequential tasks.",
			Acceptance: "Reviewed drawings, approved verification evidence and signed handover.", Version: 1}
		s.Projects.Add(project)
		details := ItemDetails{Material: "As specified", Drawing: fmt.Sprintf("DRW-A%d", p+1), Source: "Make", Process: "Assembly and verification",
			Tolerance: "Per approved drawing", Finish: "Per specification", Notes: "Demonstration assembly"}
		assembly := &Item{ID: database.NewID(), ProjectID: project.ID, Code: fmt.Sprintf("ASM-%d", p+1), Name: name, Type: "Assembly",
			Qty: 1, Unit: "Nos", Rev: "A", Status: "In design", Details: details, Version: 1}
		details.Material, details.Drawing = "IS 2062 steel", fmt.Sprintf("DRW-P%d", p+1)
		part := &Item{ID: database.NewID(), ProjectID: project.ID, ParentID: &assembly.ID, Code: fmt.Sprintf("PART-%d", p+1),
			Name: fmt.Sprintf("Mounting bracket %d", p+1), Type: "Part", Qty: 1, Unit: "Nos", Rev: "A", Status: "In design", Details: details, Version: 1}
		s.Items.Add(assembly)
		s.Items.Add(part)

		var previous []uuid.UUID
		var ids []uuid.UUID
		for j, label := range labels {
			status := "Backlog"
			switch {
			case j < 2:
				status = "Done"
			case j == 2:
				status = current[p]
			}
			x := spec{Title: label + " — " + name, ProjectID: project.ID, OwnerID: *worker, ReviewerID: &lead, Type: "General",
				StartDate: day(j*2 - 9 + p), DueDate: day(j*2 - 7 + p), Estimate: float64(4 + (j%4)*2), Approval: true,
				Description: "Demo deliverable: " + label, Acceptance: "Acceptance criteria verified with review evidence.",
				Checks: []string{"Deliverable prepared", "Technical verification complete"}}
			switch {
			case j == 5:
				x.Type, x.ItemID = "Part", &part.ID
			case j == 6:
				x.Type, x.ItemID = "Assembly", &assembly.ID
			case j < 5:
				x.Type = "Design"
			}
			if j == 2 {
				x.Priority = "High"
			} else if j == 9 {
				x.Priority = "Critical"
			}
			// The last two tasks of each project belong to the manager and are reviewed by the administrator.
			if j >= 8 && lead != admin {
				x.OwnerID, x.ReviewerID = lead, &admin
			}
			t := s.newTask(x, "Demo task assigned with planned dates.")
			t.Code, t.Stage, t.CreatedAt = fmt.Sprintf("TSK-%04d", p*10+j+1), "Detailed design", *ago(15)
			t.Status = status
			if previous != nil {
				t.Deps = previous
			}
			for c := range t.Checks {
				t.Checks[c].Done = status == "Done" || status == "Review"
			}
			if status == "Done" {
				t.ApprovedRev, t.ApprovedBy, t.CompletedAt = t.Rev, leadName, ago(8-j-p)
				s.Logs.Add(&Log{ID: database.NewID(), TaskID: t.ID, UserID: *worker, Date: day(-8 + p + j), Hours: float64(3 + j), Note: "Demo completed work entry"})
			}
			if status == "In progress" {
				s.Logs.Add(&Log{ID: database.NewID(), TaskID: t.ID, UserID: *worker, Date: day(-1), Hours: 1.5, Note: "Demo work in progress"})
			}
			if status == "Blocked" {
				t.Blocker = "Awaiting customer interface drawing"
			}
			if j <= 2 {
				t.StartedAt = ago(10 - j)
			}
			previous, ids = []uuid.UUID{t.ID}, append(ids, t.ID)
		}
		s.Milestones.Add(&Milestone{ID: database.NewID(), Title: name + " design gate", ProjectID: project.ID, OwnerID: lead,
			DueDate: day(8 + p), Stage: "Detailed design", Status: "In progress", TaskIDs: ids[:5], Criteria: "Five design deliverables approved."})
		if p == 2 {
			s.Risks.Add(&Risk{ID: database.NewID(), Title: "Customer drawing confirmation — DEMO", ProjectID: project.ID, TaskID: &ids[2],
				OwnerID: lead, DueDate: day(1), Category: "Design", Probability: 4, Impact: 4, Status: "Open", Mitigation: "Obtain the signed interface drawing."})
		}
	}
	tpl := &Template{ID: database.NewID(), Name: "Weekly project review", Type: "General", Estimate: 2, Duration: 1, Approval: true,
		Description: "Review blockers, delivery dates and next actions.", Acceptance: "Review actions recorded and independently approved.",
		Checks: []string{"Review overdue tasks", "Confirm owners and dates", "Record decisions"}}
	s.Templates.Add(tpl)
	s.Templates.Add(&Template{ID: database.NewID(), Name: "Design verification package", Type: "Design", Estimate: 8, Duration: 3, Approval: true,
		Description: "Prepare and independently verify a design deliverable.", Acceptance: "Design inputs and verification evidence approved.",
		Checks: []string{"Design inputs confirmed", "Calculations checked", "Drawing reviewed"}})
	s.log("Loaded 50 demo tasks", "Demo workspace")
	return nil
}
