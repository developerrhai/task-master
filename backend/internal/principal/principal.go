// Package principal carries the signed-in caller through the request context.
package principal

import (
	"context"

	"github.com/google/uuid"
)

// Company roles.
const (
	RoleAdmin    = "admin"
	RoleManager  = "manager"
	RoleEngineer = "engineer"
)

type Principal struct {
	UserID    uuid.UUID
	CompanyID uuid.UUID // zero for the platform console
	Name      string
	Role      string
	Platform  bool
}

// Manager reports whether the caller plans work, approves and administers the company.
func (p Principal) Manager() bool { return p.Role == RoleAdmin || p.Role == RoleManager }

type key struct{}

func With(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, key{}, p)
}

func From(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(key{}).(Principal)
	return p, ok
}

func Must(ctx context.Context) Principal {
	p, _ := From(ctx)
	return p
}
