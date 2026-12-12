// Command migrate prepares the database.
//
//	migrate bootstrap      create roles tm_owner / tm_app and the database (needs ADMIN_DATABASE_URL, run once)
//	migrate up | status    apply or list migrations as tm_owner (MIGRATE_DATABASE_URL)
//	migrate down-to 0      development only
//	migrate create-super-admin <email> <name>   password from SUPER_ADMIN_PASSWORD
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	migrations "github.com/rhai/taskmanager/backend/db"
	"github.com/rhai/taskmanager/backend/internal/auth"
	"github.com/rhai/taskmanager/backend/internal/config"
	"github.com/rhai/taskmanager/backend/internal/database"
	"github.com/rhai/taskmanager/backend/internal/validation"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "migrate:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	cfg, cfgErr := config.Load()
	if len(args) == 0 {
		return errors.New("usage: migrate bootstrap|up|status|down-to <n>|create-super-admin <email> <name>")
	}
	if args[0] == "bootstrap" {
		return bootstrap(ctx, os.Getenv("ADMIN_DATABASE_URL"), env("DB_NAME", "rhai_taskmanager"),
			os.Getenv("DB_OWNER_PASSWORD"), os.Getenv("DB_APP_PASSWORD"))
	}
	if cfg.OwnerURL == "" {
		return fmt.Errorf("MIGRATE_DATABASE_URL is required (%v)", cfgErr)
	}
	switch args[0] {
	case "create-super-admin":
		if len(args) != 3 {
			return errors.New("usage: create-super-admin <email> <name>")
		}
		return superAdmin(ctx, cfg.OwnerURL, args[1], args[2], os.Getenv("SUPER_ADMIN_PASSWORD"))
	case "up", "status", "down-to":
		return migrate(ctx, cfg, args)
	}
	return fmt.Errorf("unknown command %q", args[0])
}

func migrate(ctx context.Context, cfg config.Config, args []string) error {
	pool, err := pgxpool.New(ctx, cfg.OwnerURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()
	sub, err := fs.Sub(migrations.FS, "migrations")
	if err != nil {
		return err
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, sub)
	if err != nil {
		return err
	}
	switch args[0] {
	case "up":
		res, err := provider.Up(ctx)
		for _, r := range res {
			fmt.Println("applied", r.Source.Path)
		}
		return err
	case "status":
		res, err := provider.Status(ctx)
		for _, s := range res {
			fmt.Println(s.State, s.Source.Path)
		}
		return err
	}
	if cfg.Production() || len(args) != 2 {
		return errors.New("down-to <n> works only in development")
	}
	n, err := strconv.ParseInt(args[1], 10, 64)
	if err != nil {
		return err
	}
	_, err = provider.DownTo(ctx, n)
	return err
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// bootstrap is idempotent. The role names are specific to this app: the server hosts other databases.
func bootstrap(ctx context.Context, adminURL, dbName, ownerPassword, appPassword string) error {
	if adminURL == "" || ownerPassword == "" || appPassword == "" {
		return errors.New("ADMIN_DATABASE_URL, DB_OWNER_PASSWORD and DB_APP_PASSWORD are required")
	}
	conn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	lit := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	for _, r := range [][2]string{{"tm_owner", ownerPassword}, {"tm_app", appPassword}} {
		var exists bool
		if err := conn.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = $1)`, r[0]).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			if _, err := conn.Exec(ctx, "CREATE ROLE "+r[0]+" LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE PASSWORD "+lit(r[1])); err != nil {
				return err
			}
		}
	}
	var exists bool
	if err := conn.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, dbName).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		if _, err := conn.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{dbName}.Sanitize()+" OWNER tm_owner"); err != nil {
			return err
		}
	}
	return nil
}

func superAdmin(ctx context.Context, url, email, name, password string) error {
	if err := validation.Password("SUPER_ADMIN_PASSWORD", password); err != nil {
		return errors.New("SUPER_ADMIN_PASSWORD needs at least 10 characters with letters and numbers")
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	_, err = conn.Exec(ctx, `INSERT INTO platform_admins (id, email, name, password_hash) VALUES ($1, $2, $3, $4)
		ON CONFLICT (email) DO UPDATE SET name = $3, password_hash = $4, failed_logins = 0, locked_until = NULL`,
		database.NewID(), strings.ToLower(email), name, hash)
	return err
}
