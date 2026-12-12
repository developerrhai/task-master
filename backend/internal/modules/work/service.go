package work

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rhai/taskmanager/backend/internal/apperror"
	"github.com/rhai/taskmanager/backend/internal/database"
	"github.com/rhai/taskmanager/backend/internal/principal"
	"github.com/rhai/taskmanager/backend/internal/storage"
)

type Service struct {
	db    *database.DB
	files *storage.Local
}

func NewService(db *database.DB, files *storage.Local) *Service {
	return &Service{db: db, files: files}
}

// Done is the response of every change: the client then reloads the workspace.
type Done struct {
	OK bool `json:"ok"`
}

// mutate runs one change under a per-company lock, applies the workflow rules and saves what differs.
// after hooks run inside the transaction once the rows are written; an error rolls everything back.
func (s *Service) mutate(ctx context.Context, fn func(*State) error, after ...func() error) (Done, error) {
	p := principal.Must(ctx)
	err := s.db.WithTenantTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, p.CompanyID.String()); err != nil {
			return err
		}
		st, err := loadState(ctx, tx, p)
		if err != nil {
			return err
		}
		if fn != nil {
			if err := fn(st); err != nil {
				return err
			}
		}
		st.finish()
		if err := st.save(ctx, tx); err != nil {
			return err
		}
		for _, f := range st.files {
			var used int64
			if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(size), 0) FROM task_files`).Scan(&used); err != nil {
				return err
			}
			if used+f.Size > companyQuota {
				return rule("The company file storage limit (1 GB) is reached.")
			}
			if err := Upsert(ctx, tx, "task_files", f); err != nil {
				return err
			}
		}
		for _, h := range after {
			if err := h(); err != nil {
				return err
			}
		}
		return nil
	})
	return Done{OK: err == nil}, err
}

// Tick runs schedules, automation and reminders for one company (background worker).
func (s *Service) Tick(ctx context.Context, companyID uuid.UUID) error {
	ctx = principal.With(ctx, principal.Principal{CompanyID: companyID, Name: "Automation", Role: principal.RoleAdmin})
	_, err := s.mutate(ctx, nil)
	return err
}

type Workspace struct {
	Me            principal.Principal `json:"-"`
	Today         string              `json:"today"`
	Settings      Settings            `json:"settings"`
	Users         []*User             `json:"users"`
	Projects      []*Project          `json:"projects"`
	Items         []*Item             `json:"items"`
	Tasks         []*Task             `json:"tasks"`
	Logs          []*Log              `json:"logs"`
	Timers        []*Timer            `json:"timers"`
	Milestones    []*Milestone        `json:"milestones"`
	Risks         []*Risk             `json:"risks"`
	Changes       []*Change           `json:"changes"`
	Documents     []*Document         `json:"documents"`
	Templates     []*Template         `json:"templates"`
	Recurring     []*Recurring        `json:"recurring"`
	Views         []*SavedView        `json:"views"`
	Notifications []*Notification     `json:"notifications"`
	Activity      []*Activity         `json:"activity"`
}

func list[T any](rows []*T) []*T {
	if rows == nil {
		return []*T{}
	}
	return rows
}

// Workspace is the single read behind every screen, trimmed to what the caller may see.
func (s *Service) Workspace(ctx context.Context) (Workspace, error) {
	p := principal.Must(ctx)
	var out Workspace
	err := s.db.WithTenantTx(ctx, func(tx pgx.Tx) error {
		st, err := loadState(ctx, tx, p)
		if err != nil {
			return err
		}
		st.describe()
		latest, err := Select[Event](ctx, tx, "task_events", "WHERE kind = 'checkin' ORDER BY created_at")
		if err != nil {
			return err
		}
		for _, e := range latest {
			if t := st.Tasks.Get(e.TaskID); t != nil {
				c := e.Data
				t.CheckIn = &c
			}
		}
		notes, err := Select[Notification](ctx, tx, "notifications",
			"WHERE ($1 OR user_id = $2) ORDER BY created_at DESC LIMIT 500", p.Manager(), p.UserID)
		if err != nil {
			return err
		}
		acts, err := Select[Activity](ctx, tx, "activity", "ORDER BY created_at DESC LIMIT 500")
		if err != nil {
			return err
		}
		logs := st.Logs.Rows
		if !p.Manager() {
			logs = slices.DeleteFunc(slices.Clone(logs), func(l *Log) bool { return l.UserID != p.UserID })
			for _, u := range st.Users {
				if u.ID != p.UserID {
					u.Phone = ""
				}
			}
		}
		views := slices.DeleteFunc(slices.Clone(st.Views.Rows), func(v *SavedView) bool { return v.UserID != p.UserID })
		out = Workspace{Today: st.Today, Settings: st.Settings, Users: list(st.Users), Projects: list(st.Projects.Rows),
			Items: list(st.Items.Rows), Tasks: list(st.Tasks.Rows), Logs: list(logs), Timers: list(st.Timers.Rows),
			Milestones: list(st.Milestones.Rows), Risks: list(st.Risks.Rows), Changes: list(st.Changes.Rows),
			Documents: list(st.Documents.Rows), Templates: list(st.Templates.Rows), Recurring: list(st.Recurring.Rows),
			Views: list(views), Notifications: list(notes), Activity: list(acts)}
		return nil
	})
	return out, err
}

type TaskDetail struct {
	Events []*Event `json:"events"`
	Files  []*File  `json:"files"`
}

// visibleFiles: managers see every file of a task, others what they sent or received.
const visibleFiles = "($2 OR from_id = $3 OR to_id = $3)"

func (s *Service) Detail(ctx context.Context, id uuid.UUID) (TaskDetail, error) {
	p := principal.Must(ctx)
	var out TaskDetail
	err := s.db.WithTenantTx(ctx, func(tx pgx.Tx) error {
		events, err := Select[Event](ctx, tx, "task_events", "WHERE task_id = $1 ORDER BY created_at, id", id)
		if err != nil {
			return err
		}
		files, err := Select[File](ctx, tx, "task_files", "WHERE task_id = $1 AND "+visibleFiles+" ORDER BY created_at", id, p.Manager(), p.UserID)
		out = TaskDetail{Events: list(events), Files: list(files)}
		return err
	})
	return out, err
}

const (
	MaxFile      = 10 << 20
	companyQuota = 1 << 30
)

// Upload stores a file and shares it with a team member.
func (s *Service) Upload(ctx context.Context, taskID, to uuid.UUID, name, note string, data []byte) (Done, error) {
	p := principal.Must(ctx)
	key := ""
	done, err := s.mutate(ctx, func(st *State) error {
		t, err := st.task(taskID)
		if err != nil {
			return err
		}
		if !st.canEdit(t) && (t.ReviewerID == nil || *t.ReviewerID != p.UserID) {
			return denied("Only the owner, reviewer or manager may upload.")
		}
		if !st.activeUser(to) {
			return apperror.Field("to_id", "Choose an active recipient.")
		}
		f := &File{ID: database.NewID(), TaskID: taskID, Name: name, Size: int64(len(data)), FromID: p.UserID, ToID: to, Note: note, CreatedAt: st.Now}
		key = p.CompanyID.String() + "/" + f.ID.String()
		st.files = append(st.files, f)
		st.history(t, p.Name, "File added for "+st.userName(to)+": "+name)
		st.log("File shared", t.Code)
		return nil
	}, func() error { return s.files.Put(key, data) })
	return done, err
}

func (s *Service) file(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*File, error) {
	p := principal.Must(ctx)
	files, err := Select[File](ctx, tx, "task_files", "WHERE id = $1 AND "+visibleFiles, id, p.Manager(), p.UserID)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, apperror.NotFound("File")
	}
	return files[0], nil
}

// Download returns the file name and bytes.
func (s *Service) Download(ctx context.Context, id uuid.UUID) (string, []byte, error) {
	var name string
	err := s.db.WithTenantTx(ctx, func(tx pgx.Tx) error {
		f, err := s.file(ctx, tx, id)
		if err == nil {
			name = f.Name
		}
		return err
	})
	if err != nil {
		return "", nil, err
	}
	data, err := s.files.Get(principal.Must(ctx).CompanyID.String() + "/" + id.String())
	if errors.Is(err, storage.ErrNotFound) {
		return "", nil, apperror.NotFound("File")
	}
	return name, data, err
}

// Acknowledge records that the recipient received a file.
func (s *Service) Acknowledge(ctx context.Context, id uuid.UUID) (Done, error) {
	p := principal.Must(ctx)
	err := s.db.WithTenantTx(ctx, func(tx pgx.Tx) error {
		f, err := s.file(ctx, tx, id)
		if err != nil {
			return err
		}
		if f.ToID != p.UserID {
			return denied("Only the recipient can acknowledge.")
		}
		_, err = tx.Exec(ctx, `UPDATE task_files SET received_at = COALESCE(received_at, now()) WHERE id = $1`, id)
		return err
	})
	return Done{OK: err == nil}, err
}

// MarkRead marks the caller's notifications (all of them for managers) as read.
func (s *Service) MarkRead(ctx context.Context) (Done, error) {
	p := principal.Must(ctx)
	err := s.db.WithTenantTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE notifications SET read = true WHERE NOT read AND ($1 OR user_id = $2)`, p.Manager(), p.UserID)
		return err
	})
	return Done{OK: err == nil}, err
}

// SaveSettings replaces the workflow and tracking rules of the company.
func (s *Service) SaveSettings(ctx context.Context, in Settings) (Done, error) {
	p := principal.Must(ctx)
	raw, err := json.Marshal(in)
	if err != nil {
		return Done{}, fmt.Errorf("work: settings: %w", err)
	}
	if err := s.db.WithTenantTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE companies SET settings = $2 WHERE id = $1`, p.CompanyID, raw)
		return err
	}); err != nil {
		return Done{}, err
	}
	return s.mutate(ctx, func(st *State) error { st.log("Workflow rules updated", "Workspace"); return nil })
}
