package work

import (
	"math"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/rhai/taskmanager/backend/internal/apperror"
	"github.com/rhai/taskmanager/backend/internal/database"
)

type TransitionInput struct {
	Action string `json:"action" validate:"oneof=forward review approve complete revert"`
	Target string `json:"target" validate:"omitempty,oneof='In progress' Backlog"`
	Reason string `json:"reason" validate:"max=2000"`
}

// Transition moves a task through the workflow.
func (s *State) Transition(id uuid.UUID, in TransitionInput) error {
	t, err := s.task(id)
	if err != nil {
		return err
	}
	if s.released(t.ItemID) || s.closed(t.ProjectID) {
		return rule("Reopen the released item or closed project first.")
	}
	action := in.Action
	if action == "forward" {
		if !s.canEdit(t) {
			return denied("Only the owner or a manager can move work forward.")
		}
		switch t.Status {
		case "Done":
			return rule("Task is already complete.")
		case "Review":
			action = "complete"
		default:
			if !s.depsDone(t) {
				return rule("Complete predecessor tasks first.")
			}
			if t.Status == "Backlog" || t.Status == "Blocked" {
				t.Status, t.Blocker, t.ReworkHold = "In progress", "", false
				s.history(t, s.P.Name, "Moved forward to In progress")
				s.log("Task moved forward", t.Code)
				return nil
			}
			if !checklistDone(t) {
				return rule("Complete the checklist before moving forward.")
			}
			t.ReworkHold = false
			action = "complete"
			if t.Approval {
				action = "review"
			}
		}
	}

	switch action {
	case "revert":
		return s.revert(t, in)
	case "review", "complete":
		if !s.canEdit(t) {
			return denied("Only the task owner or a manager may change task progress.")
		}
		if t.Status == "Done" {
			return rule("Use Edit task to reopen completed work.")
		}
		if action == "review" {
			if !s.depsDone(t) {
				return rule("Complete predecessors before requesting review.")
			}
			t.Status = "Review"
		} else {
			if err := s.gateError(t); err != nil {
				return err
			}
			t.Status = "Done"
		}
	case "approve":
		if t.Status != "Review" {
			return rule("Submit the task for review first.")
		}
		if !s.manager() && (t.ReviewerID == nil || *t.ReviewerID != s.P.UserID) {
			return denied("Only the assigned reviewer or a manager may approve.")
		}
		if t.OwnerID == s.P.UserID {
			return denied("The task owner cannot approve their own work. Use a separate reviewer.")
		}
		if !checklistDone(t) || !s.depsDone(t) {
			return rule("Complete the checklist and predecessors before approval.")
		}
		t.ApprovedRev, t.ApprovedBy = t.Rev, s.P.Name
	}
	s.history(t, s.P.Name, action+" · revision "+t.Rev)
	s.log("Task "+action, t.Code)
	return nil
}

// revert returns work for correction: approval and checklist are cleared, history is kept.
func (s *State) revert(t *Task, in TransitionInput) error {
	reason := strings.TrimSpace(in.Reason)
	reviewer := t.ReviewerID != nil && *t.ReviewerID == s.P.UserID
	switch {
	case !s.canEdit(t) && !reviewer:
		return denied("Only the owner, reviewer or a manager may return work.")
	case t.Status == "Done" && !s.manager():
		return denied("A manager must reopen completed work.")
	case t.Status == "Backlog":
		return rule("Task is already in Backlog.")
	case s.timerOn(t.ID) != nil:
		return rule("Stop the work timer first.")
	case reason == "":
		return apperror.Field("reason", "A return reason is required.")
	}
	var codes []string
	for _, x := range s.Tasks.Rows {
		if (slices.Contains(x.Deps, t.ID) || (t.ParentID != nil && x.ID == *t.ParentID)) && x.Status != "Backlog" {
			codes = append(codes, x.Code)
		}
	}
	if len(codes) > 0 {
		return rule("Return dependent work first: %s", strings.Join(codes, ", "))
	}
	target := in.Target
	if target == "" {
		target = "In progress"
	}
	from := t.Status
	s.invalidate(t)
	t.Status, t.CompletedAt, t.ReworkHold, t.ProgressPct = target, nil, true, 0
	for i := range t.Checks {
		t.Checks[i].Done = false
	}
	s.history(t, s.P.Name, "Reverted "+from+" → "+t.Status+": "+reason)
	s.comment(t, "Rework requested: "+reason)
	s.log("Task returned for rework", t.Code)
	return nil
}

func (s *State) comment(t *Task, text string) {
	s.events = append(s.events, &Event{ID: database.NewID(), TaskID: t.ID, Kind: "comment", By: s.P.Name, Text: text, CreatedAt: s.Now})
}

type CommentInput struct {
	Text string `json:"text" validate:"required,max=4000"`
}

func (s *State) AddComment(id uuid.UUID, in CommentInput) error {
	t, err := s.task(id)
	if err != nil {
		return err
	}
	text := strings.TrimSpace(in.Text)
	if text == "" {
		return apperror.Field("text", "Enter a comment.")
	}
	s.comment(t, text)
	s.log("Comment added", t.Code)
	return nil
}

type CheckInput struct {
	Index int  `json:"index" validate:"min=0"`
	Done  bool `json:"done"`
}

func (s *State) SetCheck(id uuid.UUID, in CheckInput) error {
	t, err := s.task(id)
	if err != nil {
		return err
	}
	if !s.canEdit(t) {
		return denied("Only the task owner or a manager may update the checklist.")
	}
	if t.Status == "Done" {
		return rule("Reopen this task before modifying its checklist.")
	}
	if in.Index >= len(t.Checks) {
		return apperror.NotFound("Checklist item")
	}
	t.Checks = slices.Clone(t.Checks)
	t.Checks[in.Index].Done = in.Done
	s.invalidate(t)
	s.log("Checklist updated", t.Code)
	return nil
}

type LogInput struct {
	Date  string  `json:"date" validate:"date"`
	Hours float64 `json:"hours" validate:"gt=0,lte=24"`
	Note  string  `json:"note" validate:"max=1000"`
}

func (s *State) addLog(t *Task, userID uuid.UUID, in LogInput) error {
	if in.Date > s.Today {
		return apperror.Field("date", "Cannot log time for a future date.")
	}
	sum := in.Hours
	for _, l := range s.Logs.Rows {
		if l.UserID == userID && l.Date == in.Date {
			sum += l.Hours
		}
	}
	if sum > 24 {
		return apperror.Field("hours", "Daily logged time cannot exceed 24 hours.")
	}
	s.Logs.Add(&Log{ID: database.NewID(), TaskID: t.ID, UserID: userID, Date: in.Date, Hours: math.Round(in.Hours*100) / 100, Note: strings.TrimSpace(in.Note)})
	return nil
}

func (s *State) LogTime(id uuid.UUID, in LogInput) error {
	t, err := s.task(id)
	if err != nil {
		return err
	}
	if !s.canEdit(t) {
		return denied("You can log time only on your own tasks.")
	}
	if err := s.addLog(t, s.P.UserID, in); err != nil {
		return err
	}
	s.log("Time logged", t.Code)
	return nil
}

func (s *State) StartTimer(id uuid.UUID) error {
	t, err := s.task(id)
	if err != nil {
		return err
	}
	if !s.canEdit(t) {
		return denied("Only the task owner or a manager may track work.")
	}
	if s.timerOn(id) != nil {
		return rule("A timer is already running on this task.")
	}
	for _, x := range s.Timers.Rows {
		if x.UserID == s.P.UserID {
			if other := s.Tasks.Get(x.TaskID); other != nil {
				return rule("Stop your active timer on %s first.", other.Code)
			}
		}
	}
	if t.Status != "In progress" {
		return rule("Set the task to In progress before starting the timer.")
	}
	s.Timers.Add(&Timer{ID: database.NewID(), TaskID: id, UserID: s.P.UserID, StartedAt: s.Now})
	s.log("Timer started", t.Code)
	return nil
}

// StopTimer records the confirmed duration and removes the timer.
func (s *State) StopTimer(id uuid.UUID, in LogInput) error {
	t, err := s.task(id)
	if err != nil {
		return err
	}
	timer := s.timerOn(id)
	if timer == nil {
		return rule("No timer is running on this task.")
	}
	if timer.UserID != s.P.UserID && !s.manager() {
		return denied("Only the timer owner or a manager may stop it.")
	}
	if in.Note == "" {
		in.Note = "Recorded using work timer"
	}
	if err := s.addLog(t, timer.UserID, in); err != nil {
		return err
	}
	s.Timers.Remove(timer.ID)
	s.log("Timer stopped and time logged", t.Code)
	return nil
}

type CheckInInput struct {
	Confidence string `json:"confidence" validate:"oneof='On track' 'At risk' 'Off track'"`
	Done       string `json:"done" validate:"max=2000"`
	Next       string `json:"next" validate:"required,max=2000"`
	Blocker    string `json:"blocker" validate:"max=2000"`
}

func (s *State) AddCheckIn(id uuid.UUID, in CheckInInput) error {
	t, err := s.task(id)
	if err != nil {
		return err
	}
	if !s.canEdit(t) {
		return denied("Owner or manager access is required.")
	}
	c := CheckIn{At: s.Now, By: s.P.Name, Confidence: in.Confidence, Done: in.Done, Next: in.Next, Blocker: in.Blocker}
	s.events = append(s.events, &Event{ID: database.NewID(), TaskID: id, Kind: "checkin", By: s.P.Name, Data: c, CreatedAt: s.Now})
	s.history(t, s.P.Name, "Check-in: "+c.Confidence+" | Completed: "+c.Done+" | Next: "+c.Next+" | Support: "+c.Blocker)
	s.log("Progress check-in recorded", t.Code)
	return nil
}
