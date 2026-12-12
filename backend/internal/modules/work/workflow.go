package work

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/rhai/taskmanager/backend/internal/apperror"
)

const automation = "Workflow automation"

// finish runs after every change, in the order: recurring schedules, workflow rules,
// timestamps and history, reminders.
func (s *State) finish() {
	s.runRecurring()
	s.runWorkflow()
	s.stamp()
	s.collectNotifications()
}

func (s *State) runWorkflow() {
	a := s.Settings.Automation
	if !a.Enabled {
		return
	}
	for range s.Tasks.Rows {
		changed := false
		for _, t := range s.Tasks.Rows {
			if s.closed(t.ProjectID) {
				continue
			}
			ready := len(t.Deps) > 0 && s.depsDone(t)
			if a.AutoStart && t.Status == "Backlog" && ready && t.StartDate <= s.Today && !s.released(t.ItemID) {
				t.Status, changed = "In progress", true
				s.history(t, automation, "Predecessors completed; task started automatically.")
			}
			if a.AutoReview && !t.ReworkHold && t.Status == "In progress" && t.Approval && len(t.Checks) > 0 && checklistDone(t) &&
				s.depsDone(t) && s.timerOn(t.ID) == nil && len(s.controlGate(t)) == 0 && !s.openSubtasks(t) {
				t.Status, changed = "Review", true
				s.history(t, automation, "Completed checklist submitted for independent review.")
			}
			if a.AutoComplete && t.Status == "Review" && t.Approval && t.ApprovedRev == t.Rev && len(s.gate(t)) == 0 {
				t.Status, changed = "Done", true
				s.history(t, automation, "Approved revision completed automatically.")
			}
		}
		if !changed {
			break
		}
	}
	for _, m := range s.Milestones.Rows {
		if m.Status == "Planned" && slices.ContainsFunc(m.TaskIDs, func(id uuid.UUID) bool {
			t := s.Tasks.Get(id)
			return t != nil && t.Status != "Backlog"
		}) {
			m.Status = "In progress"
		}
	}
}

// stamp maintains versions, lifecycle times and the change history of edited tasks.
func (s *State) stamp() {
	for _, t := range s.Tasks.Rows {
		if !s.Tasks.Changed(t) {
			continue
		}
		old := s.Tasks.Original(t)
		t.UpdatedAt = s.Now
		if old == nil {
			t.CreatedAt, t.StatusAt, t.Version = s.Now, s.Now, 1
			if t.BaselineDue == "" {
				t.BaselineDue = t.DueDate
			}
			if t.Status == "In progress" {
				t.StartedAt = &s.Now
			}
			continue
		}
		t.Version = old.Version + 1
		var diffs []string
		diff := func(label, a, b string) {
			if a != b {
				diffs = append(diffs, fmt.Sprintf("%s: %s → %s", label, orDash(a), orDash(b)))
			}
		}
		diff("status", old.Status, t.Status)
		diff("owner", s.userName(old.OwnerID), s.userName(t.OwnerID))
		diff("due", old.DueDate, t.DueDate)
		diff("priority", old.Priority, t.Priority)
		diff("revision", old.Rev, t.Rev)
		diff("estimate", fmt.Sprint(old.Estimate), fmt.Sprint(t.Estimate))
		diff("progress", fmt.Sprint(old.ProgressPct), fmt.Sprint(t.ProgressPct))
		if len(diffs) > 0 {
			s.history(t, s.P.Name, strings.Join(diffs, " | "))
		}
		if old.Status == t.Status {
			continue
		}
		t.StatusAt = s.Now
		if t.Status == "In progress" && t.StartedAt == nil {
			t.StartedAt = &s.Now
		}
		if t.Status == "Done" {
			t.CompletedAt = &s.Now
		} else if old.Status == "Done" {
			t.CompletedAt = nil
		}
	}
}

func orDash(v string) string {
	if v == "" {
		return "—"
	}
	return v
}

func (s *State) collectNotifications() {
	a := s.Settings.Automation
	if !a.Enabled {
		return
	}
	for _, t := range s.Tasks.Rows {
		old, id := s.Tasks.Original(t), t.ID.String()
		stamp := t.UpdatedAt.Format("20060102150405.000000")
		if old == nil {
			s.notify(t, "Assignment", t.OwnerID, id+":created")
		} else {
			if old.OwnerID != t.OwnerID {
				s.notify(t, "Assignment", t.OwnerID, id+":owner:"+t.OwnerID.String()+":"+stamp)
			}
			if old.Status != t.Status {
				kind, to := "Status changed", t.OwnerID
				switch t.Status {
				case "Review":
					kind = "Review requested"
					if t.ReviewerID != nil {
						to = *t.ReviewerID
					}
				case "Done":
					kind = "Completed"
				}
				s.notify(t, kind, to, id+":status:"+t.Status+":"+stamp)
			}
		}
		if t.Status == "Done" || s.closed(t.ProjectID) {
			continue
		}
		days := daysBetween(s.Today, t.DueDate)
		if days >= 0 && days <= a.DueSoon {
			kind := "Due soon"
			if days == 0 {
				kind = "Due today"
			}
			s.notify(t, kind, t.OwnerID, id+":due:"+s.Today+":"+t.DueDate)
		}
		if days < 0 {
			s.notify(t, "Overdue", t.OwnerID, id+":overdue:"+s.Today+":"+t.DueDate)
			if p := s.Projects.Get(t.ProjectID); p != nil && -days >= a.EscalateDays {
				s.notify(t, "Manager escalation", p.OwnerID, id+":escalation:"+s.Today+":"+t.DueDate)
			}
		}
	}
}

// runRecurring creates at most one occurrence per schedule per day; missed dates roll forward.
func (s *State) runRecurring() {
	for _, r := range s.Recurring.Rows {
		if !r.Active || r.NextDate > s.Today || r.LastRun == s.Today {
			continue
		}
		tpl := s.Templates.Get(r.TemplateID)
		if tpl == nil || s.closed(r.ProjectID) {
			continue
		}
		if r.LastTaskID != nil && !r.AllowOverlap {
			if prev := s.Tasks.Get(*r.LastTaskID); prev != nil && prev.Status != "Done" {
				continue
			}
		}
		spec := tpl.spec()
		spec.Title, spec.ProjectID, spec.OwnerID, spec.ReviewerID = tpl.Name+" · "+s.Today, r.ProjectID, r.OwnerID, r.ReviewerID
		spec.StartDate, spec.DueDate = s.Today, addDays(s.Today, tpl.Duration-1)
		if err := s.requirePlanning(spec); err != nil {
			r.Error = messageOf(err)
			continue
		}
		t := s.newTask(spec, "Recurring schedule: "+r.Name)
		t.RecurringID = &r.ID
		r.Error, r.LastTaskID, r.LastRun, r.NextDate = "", &t.ID, s.Today, addDays(s.Today, r.IntervalDays)
		s.log("Recurring task created", t.Code)
	}
}

// messageOf is the user-facing text of a rule error.
func messageOf(err error) string {
	var ae *apperror.Error
	if errors.As(err, &ae) {
		for _, m := range ae.Fields {
			return m
		}
		return ae.Message
	}
	return err.Error()
}
