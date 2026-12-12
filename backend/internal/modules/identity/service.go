// Package identity handles sign-in, sessions and the company's team accounts.
package identity

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rhai/taskmanager/backend/internal/apperror"
	"github.com/rhai/taskmanager/backend/internal/auth"
	"github.com/rhai/taskmanager/backend/internal/database"
	"github.com/rhai/taskmanager/backend/internal/principal"
)

const (
	maxFailures = 5
	lockFor     = 15 * time.Minute
)

type Service struct {
	db     *database.DB
	tokens *auth.Tokens
}

func NewService(db *database.DB, tokens *auth.Tokens) *Service {
	return &Service{db: db, tokens: tokens}
}

type Me struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	Role        string    `json:"role"`
	Platform    bool      `json:"platform"`
	CompanyCode string    `json:"company_code"`
	CompanyName string    `json:"company_name"`
}

type Session struct {
	AccessToken string `json:"access_token"`
	User        Me     `json:"user"`
	refresh     string
}

type LoginInput struct {
	CompanyCode string `json:"company_code" validate:"max=40"` // empty for the Super Admin console
	Email       string `json:"email" validate:"required,email"`
	Password    string `json:"password" validate:"required,max=128"`
}

var errCredentials = apperror.New(401, apperror.CodeInvalidCredentials, "Company, email or password did not match an active user.")

type account struct {
	id     uuid.UUID
	hash   string
	locked *time.Time
}

// verify checks the password and counts failures. table is "users" or "platform_admins".
func verify(ctx context.Context, tx pgx.Tx, table string, a account, password string) (bool, error) {
	if a.locked != nil && a.locked.After(time.Now()) {
		return false, apperror.New(429, apperror.CodeAccountLocked, "Too many failed attempts. Try again in 15 minutes.")
	}
	if !auth.VerifyPassword(password, a.hash) {
		_, err := tx.Exec(ctx, `UPDATE `+table+` SET failed_logins = failed_logins + 1,
			locked_until = CASE WHEN failed_logins + 1 >= $2 THEN $3::timestamptz ELSE NULL END WHERE id = $1`,
			a.id, maxFailures, time.Now().Add(lockFor))
		return false, err
	}
	_, err := tx.Exec(ctx, `UPDATE `+table+` SET failed_logins = 0, locked_until = NULL WHERE id = $1`, a.id)
	return true, err
}

func (s *Service) Login(ctx context.Context, in LoginInput) (Session, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	var out Session
	ok := false
	// A failed attempt must still commit its counter, so the rejection is returned after the transaction.
	err := s.db.WithTx(ctx, func(tx pgx.Tx) error {
		var a account
		me := Me{Email: email}
		var companyID uuid.UUID
		table := "platform_admins"
		if code := strings.TrimSpace(in.CompanyCode); code == "" {
			me.Platform, me.Role = true, "super_admin"
			err := tx.QueryRow(ctx, `SELECT id, name, password_hash, locked_until FROM platform_admins WHERE email = $1`, email).
				Scan(&a.id, &me.Name, &a.hash, &a.locked)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		} else {
			table = "users"
			var status string
			err := tx.QueryRow(ctx, `SELECT id, code, name, status FROM companies WHERE lower(code) = lower($1)`, code).
				Scan(&companyID, &me.CompanyCode, &me.CompanyName, &status)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			if companyID != uuid.Nil {
				if err := database.SetTenant(ctx, tx, companyID); err != nil {
					return err
				}
				err = tx.QueryRow(ctx, `SELECT id, name, role, password_hash, locked_until FROM users WHERE email = $1 AND status = 'Active'`, email).
					Scan(&a.id, &me.Name, &me.Role, &a.hash, &a.locked)
				if err != nil && !errors.Is(err, pgx.ErrNoRows) {
					return err
				}
				if status != "active" && a.id != uuid.Nil && auth.VerifyPassword(in.Password, a.hash) {
					return apperror.New(403, apperror.CodeCompanySuspended, "This company account is suspended. Contact RHAI support.")
				}
			}
		}
		if a.id == uuid.Nil {
			auth.VerifyPassword(in.Password, "") // same work for unknown accounts
			return nil
		}
		var err error
		if ok, err = verify(ctx, tx, table, a, in.Password); err != nil || !ok {
			return err
		}
		me.ID = a.id
		out, err = s.startSession(ctx, tx, me, companyID)
		return err
	})
	if err == nil && !ok {
		err = errCredentials
	}
	return out, err
}

func (s *Service) startSession(ctx context.Context, tx pgx.Tx, me Me, companyID uuid.UUID) (Session, error) {
	secret, err := auth.NewSecret()
	if err != nil {
		return Session{}, err
	}
	id := database.NewID()
	var company *uuid.UUID
	if companyID != uuid.Nil {
		company = &companyID
	}
	if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE expires_at < now()`); err != nil {
		return Session{}, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO sessions (id, user_id, company_id, token_hash, expires_at) VALUES ($1, $2, $3, $4, $5)`,
		id, me.ID, company, auth.HashSecret(secret), time.Now().Add(auth.RefreshTTL)); err != nil {
		return Session{}, err
	}
	token, err := s.tokens.Access(me.ID, companyID, id)
	return Session{AccessToken: token, User: me, refresh: id.String() + "." + secret}, err
}

// Refresh issues a new access token for a valid cookie.
func (s *Service) Refresh(ctx context.Context, cookie string) (Session, error) {
	idText, secret, _ := strings.Cut(cookie, ".")
	id, err := uuid.Parse(idText)
	if err != nil {
		return Session{}, apperror.Unauthorized()
	}
	var userID uuid.UUID
	var companyID *uuid.UUID
	err = s.db.WithTx(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `UPDATE sessions SET expires_at = $3 WHERE id = $1 AND token_hash = $2 AND expires_at > now()
			RETURNING user_id, company_id`, id, auth.HashSecret(secret), time.Now().Add(auth.RefreshTTL)).Scan(&userID, &companyID)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, apperror.Unauthorized()
	}
	if err != nil {
		return Session{}, err
	}
	claims := auth.Claims{UserID: userID, SessionID: id}
	if companyID != nil {
		claims.CompanyID = *companyID
	}
	me, err := s.me(ctx, claims)
	if err != nil {
		return Session{}, err
	}
	token, err := s.tokens.Access(userID, claims.CompanyID, id)
	return Session{AccessToken: token, User: me, refresh: cookie}, err
}

func (s *Service) Logout(ctx context.Context, cookie string) error {
	idText, secret, _ := strings.Cut(cookie, ".")
	id, err := uuid.Parse(idText)
	if err != nil {
		return nil
	}
	return s.db.WithTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM sessions WHERE id = $1 AND token_hash = $2`, id, auth.HashSecret(secret))
		return err
	})
}

// me re-reads the account so deactivation and suspension apply at once.
func (s *Service) me(ctx context.Context, c auth.Claims) (Me, error) {
	me := Me{ID: c.UserID}
	err := s.db.WithTx(ctx, func(tx pgx.Tx) error {
		var alive bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM sessions WHERE id = $1 AND user_id = $2 AND expires_at > now())`,
			c.SessionID, c.UserID).Scan(&alive); err != nil {
			return err
		}
		if !alive {
			return pgx.ErrNoRows
		}
		if c.CompanyID == uuid.Nil {
			me.Platform, me.Role = true, "super_admin"
			return tx.QueryRow(ctx, `SELECT name, email FROM platform_admins WHERE id = $1`, c.UserID).Scan(&me.Name, &me.Email)
		}
		if err := database.SetTenant(ctx, tx, c.CompanyID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT u.name, u.email, u.role, c.code, c.name FROM users u JOIN companies c ON c.id = u.company_id
			WHERE u.id = $1 AND u.status = 'Active' AND c.status = 'active'`, c.UserID).
			Scan(&me.Name, &me.Email, &me.Role, &me.CompanyCode, &me.CompanyName)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return me, apperror.Unauthorized()
	}
	return me, err
}

// Load implements middleware.PrincipalLoader.
func (s *Service) Load(ctx context.Context, c auth.Claims) (principal.Principal, error) {
	me, err := s.me(ctx, c)
	if err != nil {
		return principal.Principal{}, err
	}
	role := me.Role
	if me.Platform {
		role = ""
	}
	return principal.Principal{UserID: c.UserID, CompanyID: c.CompanyID, Name: me.Name, Role: role, Platform: me.Platform}, nil
}
