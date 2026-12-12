package identity

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rhai/taskmanager/backend/internal/apperror"
	"github.com/rhai/taskmanager/backend/internal/auth"
	"github.com/rhai/taskmanager/backend/internal/database"
	"github.com/rhai/taskmanager/backend/internal/principal"
	"github.com/rhai/taskmanager/backend/internal/validation"
)

type Done struct {
	OK bool `json:"ok"`
}

type MemberInput struct {
	Name     string `json:"name" validate:"required,max=120"`
	Email    string `json:"email" validate:"required,email"`
	Role     string `json:"role" validate:"oneof=admin manager engineer"`
	Password string `json:"password" validate:"required"`
}

type ContactInput struct {
	Email       string `json:"email" validate:"required,email"`
	Phone       string `json:"phone" validate:"max=20"`
	NotifyEmail bool   `json:"notify_email"`
}

type ResetInput struct {
	Password string `json:"password" validate:"required"`
}

type PasswordInput struct {
	Old      string `json:"old" validate:"required,max=128"`
	Password string `json:"password" validate:"required"`
}

type CapacityInput struct {
	Capacity map[uuid.UUID]float64 `json:"capacity" validate:"required,max=1000,dive,min=0,max=168"`
}

func (s *Service) audit(ctx context.Context, tx pgx.Tx, action, ref string) error {
	_, err := tx.Exec(ctx, `INSERT INTO activity (id, company_id, by_name, action, ref) VALUES ($1, app_company_id(), $2, $3, $4)`,
		database.NewID(), principal.Must(ctx).Name, action, ref)
	return err
}

func (s *Service) team(ctx context.Context, fn func(tx pgx.Tx) error) (Done, error) {
	err := s.db.WithTenantTx(ctx, fn)
	return Done{OK: err == nil}, err
}

// target reads the member being changed. Only an admin may change another admin.
func (s *Service) target(ctx context.Context, tx pgx.Tx, id uuid.UUID) (name, status string, err error) {
	var role string
	err = tx.QueryRow(ctx, `SELECT name, status, role FROM users WHERE id = $1 FOR UPDATE`, id).Scan(&name, &status, &role)
	if errors.Is(err, pgx.ErrNoRows) {
		return name, status, apperror.NotFound("Team member")
	}
	if err == nil && role == principal.RoleAdmin && principal.Must(ctx).Role != principal.RoleAdmin {
		return name, status, apperror.Forbidden()
	}
	return name, status, err
}

func checkSeats(ctx context.Context, tx pgx.Tx) error {
	var full bool
	if err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM users WHERE status = 'Active') >= max_users
		FROM companies WHERE id = app_company_id()`).Scan(&full); err != nil {
		return err
	}
	if full {
		return apperror.Business(apperror.CodeRule, "Your plan's user limit is reached. Contact RHAI to increase it.")
	}
	return nil
}

// CreateUser adds an account inside the current tenant transaction.
func CreateUser(ctx context.Context, tx pgx.Tx, in MemberInput) error {
	in.Name, in.Email = strings.TrimSpace(in.Name), strings.ToLower(strings.TrimSpace(in.Email))
	if in.Name == "" {
		return apperror.Field("name", "Name is required.")
	}
	if err := validation.Password("password", in.Password); err != nil {
		return err
	}
	var taken bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE lower(name) = lower($1) OR email = $2)`, in.Name, in.Email).Scan(&taken); err != nil {
		return err
	}
	if taken {
		return apperror.Field("email", "Name or email already exists.")
	}
	if err := checkSeats(ctx, tx); err != nil {
		return err
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO users (id, company_id, name, email, role, password_hash) VALUES ($1, app_company_id(), $2, $3, $4, $5)`,
		database.NewID(), in.Name, in.Email, in.Role, hash)
	return err
}

func (s *Service) AddMember(ctx context.Context, in MemberInput) (Done, error) {
	if in.Role == principal.RoleAdmin && principal.Must(ctx).Role != principal.RoleAdmin {
		return Done{}, apperror.Forbidden()
	}
	return s.team(ctx, func(tx pgx.Tx) error {
		if err := CreateUser(ctx, tx, in); err != nil {
			return err
		}
		return s.audit(ctx, tx, "Team member added", in.Name)
	})
}

func (s *Service) Contact(ctx context.Context, id uuid.UUID, in ContactInput) (Done, error) {
	phone := strings.Map(func(r rune) rune {
		if strings.ContainsRune("+ ()-", r) {
			return -1
		}
		return r
	}, in.Phone)
	if phone != "" && (len(phone) < 8 || len(phone) > 15 || strings.Trim(phone, "0123456789") != "" || phone[0] == '0') {
		return Done{}, apperror.Field("phone", "Use 8–15 digits including the country code.")
	}
	return s.team(ctx, func(tx pgx.Tx) error {
		name, _, err := s.target(ctx, tx, id)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET email = $2, phone = $3, notify_email = $4 WHERE id = $1`,
			id, strings.ToLower(in.Email), phone, in.NotifyEmail); err != nil {
			return err
		}
		return s.audit(ctx, tx, "Notification contact updated", name)
	})
}

func (s *Service) Toggle(ctx context.Context, id uuid.UUID) (Done, error) {
	if id == principal.Must(ctx).UserID {
		return Done{}, apperror.Business(apperror.CodeRule, "Cannot deactivate your current account.")
	}
	return s.team(ctx, func(tx pgx.Tx) error {
		name, status, err := s.target(ctx, tx, id)
		if err != nil {
			return err
		}
		next := "Active"
		if status == "Active" {
			next = "Inactive"
			var open bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM tasks WHERE owner_id = $1 AND status <> 'Done')`, id).Scan(&open); err != nil {
				return err
			}
			if open {
				return apperror.Business(apperror.CodeRule, "Reassign open tasks before deactivating this user.")
			}
		} else if err := checkSeats(ctx, tx); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET status = $2 WHERE id = $1`, id, next); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, id); err != nil {
			return err
		}
		return s.audit(ctx, tx, "Account "+next, name)
	})
}

func (s *Service) setPassword(ctx context.Context, tx pgx.Tx, id uuid.UUID, password string) error {
	if err := validation.Password("password", password); err != nil {
		return err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE users SET password_hash = $2, failed_logins = 0, locked_until = NULL WHERE id = $1`, id, hash)
	return err
}

// Reset sets a member's password and ends their sessions.
func (s *Service) Reset(ctx context.Context, id uuid.UUID, in ResetInput) (Done, error) {
	return s.team(ctx, func(tx pgx.Tx) error {
		name, _, err := s.target(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := s.setPassword(ctx, tx, id, in.Password); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, id); err != nil {
			return err
		}
		return s.audit(ctx, tx, "Password reset", name)
	})
}

func (s *Service) ChangePassword(ctx context.Context, in PasswordInput) (Done, error) {
	p := principal.Must(ctx)
	return s.team(ctx, func(tx pgx.Tx) error {
		var hash string
		if err := tx.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, p.UserID).Scan(&hash); err != nil {
			return err
		}
		if !auth.VerifyPassword(in.Old, hash) {
			return apperror.Field("old", "Current password did not match.")
		}
		if err := s.setPassword(ctx, tx, p.UserID, in.Password); err != nil {
			return err
		}
		return s.audit(ctx, tx, "Password changed", p.Name)
	})
}

func (s *Service) Capacity(ctx context.Context, in CapacityInput) (Done, error) {
	return s.team(ctx, func(tx pgx.Tx) error {
		for id, hours := range in.Capacity {
			if _, err := tx.Exec(ctx, `UPDATE users SET capacity = $2 WHERE id = $1`, id, hours); err != nil {
				return err
			}
		}
		return s.audit(ctx, tx, "Capacity updated", "Team")
	})
}
