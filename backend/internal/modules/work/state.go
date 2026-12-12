package work

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rhai/taskmanager/backend/internal/apperror"
	"github.com/rhai/taskmanager/backend/internal/database"
	"github.com/rhai/taskmanager/backend/internal/principal"
)

// ist is the business calendar: "today" and overdue follow Indian Standard Time.
var ist = time.FixedZone("IST", 5*3600+1800)

// State is everything a company's rules need, loaded inside one transaction.
type State struct {
	P        principal.Principal
	Now      time.Time
	Today    string
	Settings Settings
	Users    []*User

	Projects   Table[Project]
	Items      Table[Item]
	Tasks      Table[Task]
	Logs       Table[Log]
	Timers     Table[Timer]
	Milestones Table[Milestone]
	Risks      Table[Risk]
	Changes    Table[Change]
	Documents  Table[Document]
	Templates  Table[Template]
	Recurring  Table[Recurring]
	Views      Table[SavedView]

	events   []*Event
	notes    []*Notification
	activity []*Activity
	files    []*File
}

func newState(p principal.Principal) *State {
	now := time.Now().UTC().Truncate(time.Microsecond)
	return &State{P: p, Now: now, Today: now.In(ist).Format(time.DateOnly), Settings: DefaultSettings()}
}

func loadState(ctx context.Context, tx pgx.Tx, p principal.Principal) (*State, error) {
	s := newState(p)
	var raw []byte
	if err := tx.QueryRow(ctx, `SELECT settings FROM companies WHERE id = $1`, p.CompanyID).Scan(&raw); err != nil {
		return nil, fmt.Errorf("work: settings: %w", err)
	}
	if err := json.Unmarshal(raw, &s.Settings); err != nil {
		return nil, fmt.Errorf("work: settings: %w", err)
	}
	var err error
	if s.Users, err = Select[User](ctx, tx, "users", "ORDER BY created_at, name"); err != nil {
		return nil, err
	}
	for _, step := range []func() error{
		func() error { return s.Projects.load(ctx, tx, "projects", "ORDER BY created_at, code") },
		func() error { return s.Items.load(ctx, tx, "items", "ORDER BY created_at, code") },
		func() error { return s.Tasks.load(ctx, tx, "tasks", "ORDER BY created_at, code") },
		func() error { return s.Logs.load(ctx, tx, "time_logs", "ORDER BY work_date, created_at") },
		func() error { return s.Timers.load(ctx, tx, "timers", "") },
		func() error { return s.Milestones.load(ctx, tx, "milestones", "ORDER BY created_at") },
		func() error { return s.Risks.load(ctx, tx, "risks", "ORDER BY created_at") },
		func() error { return s.Changes.load(ctx, tx, "change_requests", "ORDER BY created_at") },
		func() error { return s.Documents.load(ctx, tx, "documents", "ORDER BY created_at") },
		func() error { return s.Templates.load(ctx, tx, "templates", "ORDER BY created_at") },
		func() error { return s.Recurring.load(ctx, tx, "recurring", "ORDER BY created_at") },
		func() error { return s.Views.load(ctx, tx, "saved_views", "ORDER BY created_at") },
	} {
		if err := step(); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// save writes changes in foreign-key order: parents first, deletions children first.
func (s *State) save(ctx context.Context, tx pgx.Tx) error {
	type table interface {
		save(context.Context, pgx.Tx) error
		deleteRemoved(context.Context, pgx.Tx) error
	}
	tables := []table{&s.Projects, &s.Items, &s.Tasks, &s.Logs, &s.Timers, &s.Milestones, &s.Risks,
		&s.Changes, &s.Documents, &s.Templates, &s.Recurring, &s.Views}
	for _, t := range slices.Backward(tables) {
		if err := t.deleteRemoved(ctx, tx); err != nil {
			return err
		}
	}
	for _, t := range tables {
		if err := t.save(ctx, tx); err != nil {
			return err
		}
	}
	for _, e := range s.events {
		if err := Upsert(ctx, tx, "task_events", e); err != nil {
			return err
		}
	}
	for _, n := range s.notes {
		if _, err := tx.Exec(ctx, `INSERT INTO notifications (id, company_id, dedup_key, task_id, user_id, kind, code, message)
			VALUES ($1, app_company_id(), $2, $3, $4, $5, $6, $7) ON CONFLICT (company_id, dedup_key) DO NOTHING`,
			n.ID, n.Key, n.TaskID, n.UserID, n.Kind, n.Code, n.Message); err != nil {
			return err
		}
	}
	for _, a := range s.activity {
		if err := Upsert(ctx, tx, "activity", a); err != nil {
			return err
		}
	}
	return nil
}

// --- errors and permissions ---

func rule(format string, a ...any) error {
	return apperror.Business(apperror.CodeRule, fmt.Sprintf(format, a...))
}

func denied(msg string) error {
	return apperror.New(http.StatusForbidden, apperror.CodeForbidden, msg)
}

func (s *State) manager() bool { return s.P.Manager() }

func (s *State) requireManager() error {
	if !s.manager() {
		return denied("Manager access is required.")
	}
	return nil
}

func (s *State) canEdit(t *Task) bool { return s.manager() || t.OwnerID == s.P.UserID }

// --- lookups ---

func (s *State) user(id uuid.UUID) *User {
	for _, u := range s.Users {
		if u.ID == id {
			return u
		}
	}
	return nil
}

func (s *State) userName(id uuid.UUID) string {
	if u := s.user(id); u != nil {
		return u.Name
	}
	return "—"
}

func (s *State) activeUser(id uuid.UUID) bool {
	u := s.user(id)
	return u != nil && u.Status == "Active"
}

func (s *State) task(id uuid.UUID) (*Task, error) {
	if t := s.Tasks.Get(id); t != nil {
		return t, nil
	}
	return nil, apperror.NotFound("Task")
}

func (s *State) project(id uuid.UUID) (*Project, error) {
	if p := s.Projects.Get(id); p != nil {
		return p, nil
	}
	return nil, apperror.Field("project_id", "Select an existing project.")
}

func (s *State) item(id *uuid.UUID) *Item {
	if id == nil {
		return nil
	}
	return s.Items.Get(*id)
}

func (s *State) released(id *uuid.UUID) bool {
	i := s.item(id)
	return i != nil && i.Status == "Released"
}

func (s *State) closed(projectID uuid.UUID) bool {
	p := s.Projects.Get(projectID)
	return p != nil && p.Phase == "Closed"
}

func (s *State) timerOn(taskID uuid.UUID) *Timer {
	for _, t := range s.Timers.Rows {
		if t.TaskID == taskID {
			return t
		}
	}
	return nil
}

func (s *State) actual(taskID uuid.UUID) float64 {
	var n float64
	for _, l := range s.Logs.Rows {
		if l.TaskID == taskID {
			n += l.Hours
		}
	}
	return n
}

// --- records written alongside a change ---

func (s *State) history(t *Task, by, text string) {
	s.events = append(s.events, &Event{ID: database.NewID(), TaskID: t.ID, Kind: "history", By: by, Text: text, CreatedAt: s.Now})
}

func (s *State) log(action, ref string) {
	s.activity = append(s.activity, &Activity{ID: database.NewID(), By: s.P.Name, Action: action, Ref: ref, CreatedAt: s.Now})
}

func (s *State) notify(t *Task, kind string, to uuid.UUID, key string) {
	if s.user(to) == nil {
		return
	}
	s.notes = append(s.notes, &Notification{ID: database.NewID(), Key: key, TaskID: t.ID, UserID: to, Kind: kind, Code: t.Code,
		Message: fmt.Sprintf("%s: %s — %s. Status: %s. Due: %s. Owner: %s.", kind, t.Code, t.Title, t.Status, t.DueDate, s.userName(t.OwnerID))})
}

func trim(fields ...*string) {
	for _, f := range fields {
		*f = strings.TrimSpace(*f)
	}
}

func requireDates(start, due string) error {
	if _, err := time.Parse(time.DateOnly, start); err != nil {
		return apperror.Field("start_date", "Enter a valid start date.")
	}
	if _, err := time.Parse(time.DateOnly, due); err != nil {
		return apperror.Field("due_date", "Enter a valid target date.")
	}
	if due < start {
		return apperror.Field("due_date", "Target date must be on or after the start date.")
	}
	return nil
}

func addDays(iso string, n int) string {
	d, err := time.Parse(time.DateOnly, iso)
	if err != nil {
		return iso
	}
	return d.AddDate(0, 0, n).Format(time.DateOnly)
}

func daysBetween(a, b string) int {
	x, _ := time.Parse(time.DateOnly, a)
	y, _ := time.Parse(time.DateOnly, b)
	return int(y.Sub(x).Hours() / 24)
}
