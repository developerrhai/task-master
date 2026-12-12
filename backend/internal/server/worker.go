package server

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rhai/taskmanager/backend/internal/database"
	"github.com/rhai/taskmanager/backend/internal/mail"
	"github.com/rhai/taskmanager/backend/internal/modules/work"
)

// RunWorker applies schedules, automation and reminders every minute, then sends pending e-mails.
func RunWorker(ctx context.Context, db *database.DB, svc *work.Service, mailer *mail.Mailer, appURL string) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		companies, err := activeCompanies(ctx, db)
		if err != nil {
			slog.Error("worker: companies", "err", err.Error())
		}
		for _, id := range companies {
			if err := svc.Tick(ctx, id); err != nil {
				slog.Error("worker: automation", "company_id", id, "err", err.Error())
			}
			if mailer.Enabled() {
				if err := sendMail(ctx, db, mailer, id, appURL); err != nil {
					slog.Error("worker: mail", "company_id", id, "err", err.Error())
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func activeCompanies(ctx context.Context, db *database.DB) ([]uuid.UUID, error) {
	var out []uuid.UUID
	err := db.WithTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id FROM companies WHERE status = 'active'`)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		return err
	})
	return out, err
}

type pending struct {
	ID      uuid.UUID `db:"id"`
	Email   string    `db:"email"`
	Kind    string    `db:"kind"`
	Code    string    `db:"code"`
	Message string    `db:"message"`
}

// sendMail claims a batch first, so a slow mail server never holds a transaction and nothing is sent twice.
func sendMail(ctx context.Context, db *database.DB, mailer *mail.Mailer, company uuid.UUID, appURL string) error {
	inCompany := func(fn func(pgx.Tx) error) error {
		return db.WithTx(ctx, func(tx pgx.Tx) error {
			if err := database.SetTenant(ctx, tx, company); err != nil {
				return err
			}
			return fn(tx)
		})
	}
	var batch []pending
	if err := inCompany(func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `UPDATE notifications n SET delivery = 'Sending' FROM users u
			WHERE u.id = n.user_id AND u.notify_email AND u.status = 'Active' AND n.delivery = 'In-app only'
			AND n.created_at > now() - interval '1 day'
			RETURNING n.id, u.email::text AS email, n.kind, n.code, n.message`)
		if err != nil {
			return err
		}
		batch, err = pgx.CollectRows(rows, pgx.RowToStructByName[pending])
		return err
	}); err != nil {
		return err
	}
	for _, p := range batch {
		state, body := "Email sent", p.Message
		if appURL != "" {
			body += "\n\n" + appURL
		}
		if err := mailer.Send(p.Email, p.Kind+": "+p.Code, body); err != nil {
			state = "Email failed"
			slog.Warn("worker: send", "err", err.Error())
		}
		if err := inCompany(func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE notifications SET delivery = $2 WHERE id = $1`, p.ID, state)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}
