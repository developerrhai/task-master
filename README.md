# RHAI Task Manager

Task and project management for engineering teams, sold to multiple companies. The screens follow the
client-approved prototype (`RHAI_Task_Manager_Advanced (1).html`).

| Folder | What it is |
| --- | --- |
| `backend/` | Go API, PostgreSQL. Each company's data is isolated by row-level security. |
| `frontend/` | React + TypeScript + Vite. |
| `frontend/vercel.json` | Vercel settings (root directory: `frontend`). |

## Run locally

Needs Go 1.23+, Node 20.17+ and PostgreSQL 15+.

```sh
cd backend
cp .env.example .env              # then edit passwords and JWT_SECRET

# Once: creates the database and its two roles.
ADMIN_DATABASE_URL=postgres://postgres:PASSWORD@127.0.0.1:5432/postgres \
DB_OWNER_PASSWORD=... DB_APP_PASSWORD=... go run ./cmd/migrate bootstrap

go run ./cmd/migrate up
SUPER_ADMIN_PASSWORD=... go run ./cmd/migrate create-super-admin you@example.com "Your Name"
go run ./cmd/api                  # http://localhost:8090

cd ../frontend
npm install
npm run dev                       # http://localhost:5174
```

## Who signs in where

- **Super Admin** (RHAI): `/platform`. Creates companies, sets user limits, suspends accounts.
- **Company users**: `/`, with company code, email and password. Roles: Administrator, Manager, Engineer.

An empty workspace offers **Load 50 demo tasks** on the Overview screen. Add a manager and an engineer first
so the demo work is assigned like a real team.

## How it differs from the prototype

- Records live on the server and are shared by the whole company, not saved in one browser.
- **Restore backup** and the file-transfer import are gone: restoring would overwrite other people's work.
  The JSON backup download remains.
- The separate notification service is replaced by server email (needs SMTP settings). Email and WhatsApp
  drafts still work; WhatsApp is not sent automatically.
- The demo login buttons are not on the sign-in page.
