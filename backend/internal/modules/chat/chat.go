// Package chat holds project conversations with images and task links.
package chat

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rhai/taskmanager/backend/internal/apperror"
	"github.com/rhai/taskmanager/backend/internal/database"
	"github.com/rhai/taskmanager/backend/internal/httpx"
	"github.com/rhai/taskmanager/backend/internal/principal"
	"github.com/rhai/taskmanager/backend/internal/request"
	"github.com/rhai/taskmanager/backend/internal/response"
	"github.com/rhai/taskmanager/backend/internal/storage"
)

const (
	maxImage  = 400 << 10
	maxImages = 3
)

type Image struct {
	Name string `json:"name"`
}

type Message struct {
	ID        uuid.UUID  `db:"id" json:"id"`
	ProjectID uuid.UUID  `db:"project_id" json:"project_id"`
	TaskID    *uuid.UUID `db:"task_id" json:"task_id"`
	ReplyTo   *uuid.UUID `db:"reply_to" json:"reply_to"`
	UserID    uuid.UUID  `db:"user_id" json:"user_id"`
	By        string     `db:"by_name" json:"by"`
	Text      string     `db:"text" json:"text"`
	Images    []Image    `db:"images" json:"images"`
	Deleted   bool       `db:"deleted" json:"deleted"`
	CreatedAt time.Time  `db:"created_at" json:"at"`
}

type Room struct {
	ProjectID uuid.UUID `db:"project_id" json:"project_id"`
	Messages  int       `db:"messages" json:"messages"`
}

type Done struct {
	OK bool `json:"ok"`
}

type Service struct {
	db    *database.DB
	files *storage.Local
}

func NewService(db *database.DB, files *storage.Local) *Service {
	return &Service{db: db, files: files}
}

// access: managers, the project owner and anyone owning or reviewing a task of the project.
const access = `($1 OR p.owner_id = $2 OR EXISTS (SELECT 1 FROM tasks t WHERE t.project_id = p.id AND (t.owner_id = $2 OR t.reviewer_id = $2)))`

// member checks access to a project conversation and reports whether the project is closed.
func member(ctx context.Context, tx pgx.Tx, project uuid.UUID) (closed bool, err error) {
	p := principal.Must(ctx)
	err = tx.QueryRow(ctx, `SELECT p.phase = 'Closed' FROM projects p WHERE p.id = $3 AND `+access, p.Manager(), p.UserID, project).Scan(&closed)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, apperror.NotFound("Project conversation")
	}
	return closed, err
}

func (s *Service) Rooms(ctx context.Context) ([]Room, error) {
	p := principal.Must(ctx)
	out := []Room{}
	err := s.db.WithTenantTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT p.id AS project_id, count(m.id)::int AS messages FROM projects p
			LEFT JOIN chat_messages m ON m.project_id = p.id WHERE `+access+` GROUP BY p.id, p.created_at ORDER BY p.created_at`, p.Manager(), p.UserID)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByName[Room])
		return err
	})
	return out, err
}

const columns = "id, project_id, task_id, reply_to, user_id, by_name, text, images, deleted, created_at"

func (s *Service) Messages(ctx context.Context, project uuid.UUID) ([]Message, error) {
	out := []Message{}
	err := s.db.WithTenantTx(ctx, func(tx pgx.Tx) error {
		if _, err := member(ctx, tx, project); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT * FROM (SELECT `+columns+` FROM chat_messages WHERE project_id = $1
			ORDER BY created_at DESC LIMIT 500) x ORDER BY created_at`, project)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByName[Message])
		return err
	})
	return out, err
}

func key(company, message uuid.UUID, n int) string {
	return company.String() + "/chat/" + message.String() + "-" + strconv.Itoa(n)
}

func optionalID(v string) (*uuid.UUID, error) {
	if v == "" {
		return nil, nil
	}
	id, err := uuid.Parse(v)
	if err != nil {
		return nil, apperror.BadRequest("Invalid reference.")
	}
	return &id, nil
}

// readMessage reads the multipart form: text, task_id, reply_to and up to three JPEG images.
func readMessage(w http.ResponseWriter, r *http.Request) (Message, [][]byte, error) {
	m := Message{ID: database.NewID(), Images: []Image{}}
	r.Body = http.MaxBytesReader(w, r.Body, maxImages*maxImage+1<<16)
	if err := r.ParseMultipartForm(2 << 20); err != nil {
		return m, nil, apperror.BadRequest("The message is too large.")
	}
	m.Text = strings.TrimSpace(r.FormValue("text"))
	var err error
	if m.TaskID, err = optionalID(r.FormValue("task_id")); err != nil {
		return m, nil, err
	}
	if m.ReplyTo, err = optionalID(r.FormValue("reply_to")); err != nil {
		return m, nil, err
	}
	heads := r.MultipartForm.File["images"]
	if len(heads) > maxImages || len([]rune(m.Text)) > 4000 {
		return m, nil, apperror.BadRequest("Use up to 3 images and 4000 characters.")
	}
	var blobs [][]byte
	for _, h := range heads {
		f, err := h.Open()
		if err != nil {
			return m, nil, err
		}
		data, err := io.ReadAll(f)
		f.Close()
		if err != nil || len(data) > maxImage || http.DetectContentType(data) != "image/jpeg" {
			return m, nil, apperror.BadRequest("Each image must be a JPEG under 400 KB.")
		}
		blobs = append(blobs, data)
		name := []rune(h.Filename)
		m.Images = append(m.Images, Image{Name: string(name[:min(len(name), 180)])})
	}
	if m.Text == "" && len(blobs) == 0 {
		return m, nil, apperror.Field("text", "Write a message or add an image.")
	}
	return m, blobs, nil
}

func (s *Service) post(w http.ResponseWriter, r *http.Request) {
	project, err := request.PathUUID(r, "id")
	if err != nil {
		response.WriteError(w, r, err)
		return
	}
	m, blobs, err := readMessage(w, r)
	if err != nil {
		response.WriteError(w, r, err)
		return
	}
	ctx := r.Context()
	p := principal.Must(ctx)
	err = s.db.WithTenantTx(ctx, func(tx pgx.Tx) error {
		closed, err := member(ctx, tx, project)
		if err != nil {
			return err
		}
		if closed {
			return apperror.Business(apperror.CodeRule, "Closed project conversations are read-only.")
		}
		if m.TaskID != nil {
			var ok bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM tasks WHERE id = $1 AND project_id = $2)`, m.TaskID, project).Scan(&ok); err != nil {
				return err
			}
			if !ok {
				return apperror.Field("task_id", "Linked task is unavailable.")
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO chat_messages (id, company_id, project_id, task_id, reply_to, user_id, by_name, text, images)
			VALUES ($1, app_company_id(), $2, $3, $4, $5, $6, $7, $8)`,
			m.ID, project, m.TaskID, m.ReplyTo, p.UserID, p.Name, m.Text, m.Images); err != nil {
			return err
		}
		for n, data := range blobs {
			if err := s.files.Put(key(p.CompanyID, m.ID, n), data); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		response.WriteError(w, r, err)
		return
	}
	response.Created(w, Done{OK: true})
}

// Remove blanks the sender's own message and leaves a marker.
func (s *Service) Remove(ctx context.Context, id uuid.UUID) (Done, error) {
	p := principal.Must(ctx)
	err := s.db.WithTenantTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE chat_messages SET deleted = true, text = '', images = '[]' WHERE id = $1 AND user_id = $2`, id, p.UserID)
		if err == nil && tag.RowsAffected() == 0 {
			return apperror.Forbidden()
		}
		return err
	})
	return Done{OK: err == nil}, err
}

func (s *Service) image(w http.ResponseWriter, r *http.Request) {
	id, err := request.PathUUID(r, "id")
	n, convErr := strconv.Atoi(chi.URLParam(r, "n"))
	if err != nil || convErr != nil || n < 0 || n >= maxImages {
		response.WriteError(w, r, apperror.NotFound("Image"))
		return
	}
	ctx := r.Context()
	var data []byte
	err = s.db.WithTenantTx(ctx, func(tx pgx.Tx) error {
		var project uuid.UUID
		var images []Image
		if err := tx.QueryRow(ctx, `SELECT project_id, images FROM chat_messages WHERE id = $1`, id).Scan(&project, &images); err != nil {
			return apperror.NotFound("Image")
		}
		if _, err := member(ctx, tx, project); err != nil {
			return err
		}
		if n >= len(images) {
			return apperror.NotFound("Image")
		}
		data, err = s.files.Get(key(principal.Must(ctx).CompanyID, id, n))
		return err
	})
	if err != nil {
		response.WriteError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	_, _ = w.Write(data)
}

// Mount registers the chat routes on the company router.
func Mount(r chi.Router, s *Service) {
	r.Get("/chat/rooms", httpx.Get(s.Rooms))
	r.Get("/chat/projects/{id}/messages", httpx.ByID(s.Messages))
	r.Post("/chat/projects/{id}/messages", s.post)
	r.Delete("/chat/messages/{id}", httpx.ByID(s.Remove))
	r.Get("/chat/messages/{id}/images/{n}", s.image)
}
