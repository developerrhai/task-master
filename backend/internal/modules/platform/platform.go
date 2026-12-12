// Package platform is the Super Admin console: the companies that buy the product.
package platform

import (
	"context"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rhai/taskmanager/backend/internal/apperror"
	"github.com/rhai/taskmanager/backend/internal/database"
	"github.com/rhai/taskmanager/backend/internal/httpx"
	"github.com/rhai/taskmanager/backend/internal/modules/identity"
	"github.com/rhai/taskmanager/backend/internal/principal"
)

type Company struct {
	ID        uuid.UUID `db:"id" json:"id"`
	Code      string    `db:"code" json:"code"`
	Name      string    `db:"name" json:"name"`
	Status    string    `db:"status" json:"status"`
	MaxUsers  int       `db:"max_users" json:"max_users"`
	Users     int       `db:"users" json:"users"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type CompanyInput struct {
	Code          string `json:"code" validate:"required,code"`
	Name          string `json:"name" validate:"required,max=200"`
	MaxUsers      int    `json:"max_users" validate:"min=1,max=10000"`
	AdminName     string `json:"admin_name" validate:"required,max=120"`
	AdminEmail    string `json:"admin_email" validate:"required,email"`
	AdminPassword string `json:"admin_password" validate:"required"`
}

type CompanyUpdate struct {
	Name     string `json:"name" validate:"required,max=200"`
	Status   string `json:"status" validate:"oneof=active suspended"`
	MaxUsers int    `json:"max_users" validate:"min=1,max=10000"`
}

type Service struct{ db *database.DB }

func NewService(db *database.DB) *Service { return &Service{db: db} }

// List counts users company by company, because row-level security hides them otherwise.
func (s *Service) List(ctx context.Context) ([]Company, error) {
	var out []Company
	err := s.db.WithTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, code, name, status, max_users, 0 AS users, created_at FROM companies ORDER BY created_at DESC`)
		if err != nil {
			return err
		}
		if out, err = pgx.CollectRows(rows, pgx.RowToStructByName[Company]); err != nil {
			return err
		}
		for i := range out {
			if err := database.SetTenant(ctx, tx, out[i].ID); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM users WHERE status = 'Active'`).Scan(&out[i].Users); err != nil {
				return err
			}
		}
		return nil
	})
	if out == nil {
		out = []Company{}
	}
	return out, err
}

// Provision creates a company with its first administrator.
func (s *Service) Provision(ctx context.Context, in CompanyInput) (identity.Done, error) {
	err := s.db.WithTx(ctx, func(tx pgx.Tx) error {
		id := database.NewID()
		if _, err := tx.Exec(ctx, `INSERT INTO companies (id, code, name, max_users) VALUES ($1, $2, $3, $4)`,
			id, strings.ToUpper(in.Code), strings.TrimSpace(in.Name), in.MaxUsers); err != nil {
			return err
		}
		if err := database.SetTenant(ctx, tx, id); err != nil {
			return err
		}
		return identity.CreateUser(ctx, tx, identity.MemberInput{Name: in.AdminName, Email: in.AdminEmail,
			Role: principal.RoleAdmin, Password: in.AdminPassword})
	})
	return identity.Done{OK: err == nil}, err
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, in CompanyUpdate) (identity.Done, error) {
	err := s.db.WithTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE companies SET name = $2, status = $3, max_users = $4 WHERE id = $1`,
			id, strings.TrimSpace(in.Name), in.Status, in.MaxUsers)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return apperror.NotFound("Company")
		}
		if in.Status == "suspended" {
			_, err = tx.Exec(ctx, `DELETE FROM sessions WHERE company_id = $1`, id)
		}
		return err
	})
	return identity.Done{OK: err == nil}, err
}

// Mount registers /platform routes.
func Mount(r chi.Router, s *Service) {
	r.Get("/companies", httpx.Get(s.List))
	r.Post("/companies", httpx.Body(s.Provision))
	r.Put("/companies/{id}", httpx.ByIDBody(s.Update))
}
