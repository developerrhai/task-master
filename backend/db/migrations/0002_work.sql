-- +goose Up
CREATE TABLE projects (
  id          uuid PRIMARY KEY,
  company_id  uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  code        text NOT NULL,
  name        text NOT NULL,
  owner_id    uuid NOT NULL,
  customer    text NOT NULL DEFAULT '',
  phase       text NOT NULL DEFAULT 'Requirements',
  start_date  date NOT NULL,
  due_date    date NOT NULL,
  budget      numeric(14,2) NOT NULL DEFAULT 0 CHECK (budget >= 0),
  rate        numeric(14,2) NOT NULL DEFAULT 0 CHECK (rate >= 0),
  description text NOT NULL DEFAULT '',
  acceptance  text NOT NULL DEFAULT '',
  version     int NOT NULL DEFAULT 1,
  created_at  timestamptz NOT NULL DEFAULT now(),
  UNIQUE (company_id, id),
  FOREIGN KEY (company_id, owner_id) REFERENCES users (company_id, id),
  CHECK (due_date >= start_date)
);
CREATE UNIQUE INDEX projects_code ON projects (company_id, lower(code));
SELECT app_enable_tenant_rls('projects');

CREATE TABLE items (
  id         uuid PRIMARY KEY,
  company_id uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  project_id uuid NOT NULL,
  parent_id  uuid,
  code       text NOT NULL,
  name       text NOT NULL,
  type       text NOT NULL CHECK (type IN ('Part','Assembly')),
  qty        float8 NOT NULL CHECK (qty > 0),
  unit       text NOT NULL DEFAULT 'Nos',
  rev        text NOT NULL DEFAULT 'A',
  status     text NOT NULL CHECK (status IN ('Draft','In design','Review','Released')),
  details    jsonb NOT NULL DEFAULT '{}',
  version    int NOT NULL DEFAULT 1,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (company_id, id),
  FOREIGN KEY (company_id, project_id) REFERENCES projects (company_id, id),
  FOREIGN KEY (company_id, parent_id) REFERENCES items (company_id, id) DEFERRABLE INITIALLY DEFERRED
);
CREATE UNIQUE INDEX items_code ON items (company_id, lower(code));
SELECT app_enable_tenant_rls('items');

CREATE TABLE tasks (
  id           uuid PRIMARY KEY,
  company_id   uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  code         text NOT NULL,
  title        text NOT NULL,
  project_id   uuid NOT NULL,
  item_id      uuid,
  parent_id    uuid,
  type         text NOT NULL CHECK (type IN ('General','Design','Part','Assembly')),
  owner_id     uuid NOT NULL,
  reviewer_id  uuid,
  status       text NOT NULL CHECK (status IN ('Backlog','In progress','Review','Blocked','Done')),
  priority     text NOT NULL CHECK (priority IN ('Low','Medium','High','Critical')),
  start_date   date NOT NULL,
  due_date     date NOT NULL,
  baseline_due date NOT NULL,
  estimate     float8 NOT NULL DEFAULT 0 CHECK (estimate >= 0),
  progress_pct int NOT NULL DEFAULT 0 CHECK (progress_pct BETWEEN 0 AND 99),
  rev          text NOT NULL DEFAULT 'A',
  url          text NOT NULL DEFAULT '',
  approval     boolean NOT NULL DEFAULT true,
  approved_rev text NOT NULL DEFAULT '',
  approved_by  text NOT NULL DEFAULT '',
  stage        text NOT NULL DEFAULT 'Requirements',
  discipline   text NOT NULL DEFAULT '',
  tags         text NOT NULL DEFAULT '',
  description  text NOT NULL DEFAULT '',
  acceptance   text NOT NULL DEFAULT '',
  blocker      text NOT NULL DEFAULT '',
  rework_hold  boolean NOT NULL DEFAULT false,
  checks       jsonb NOT NULL DEFAULT '[]',
  deps         uuid[] NOT NULL DEFAULT '{}',
  recurring_id uuid,
  version      int NOT NULL DEFAULT 1,
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now(),
  started_at   timestamptz,
  completed_at timestamptz,
  status_at    timestamptz NOT NULL DEFAULT now(),
  UNIQUE (company_id, id),
  FOREIGN KEY (company_id, project_id) REFERENCES projects (company_id, id),
  FOREIGN KEY (company_id, item_id) REFERENCES items (company_id, id),
  FOREIGN KEY (company_id, parent_id) REFERENCES tasks (company_id, id) DEFERRABLE INITIALLY DEFERRED,
  FOREIGN KEY (company_id, owner_id) REFERENCES users (company_id, id),
  FOREIGN KEY (company_id, reviewer_id) REFERENCES users (company_id, id),
  CHECK (due_date >= start_date)
);
CREATE UNIQUE INDEX tasks_code ON tasks (company_id, code);
CREATE INDEX tasks_project ON tasks (company_id, project_id);
CREATE INDEX tasks_owner ON tasks (company_id, owner_id);
SELECT app_enable_tenant_rls('tasks');

CREATE TABLE time_logs (
  id         uuid PRIMARY KEY,
  company_id uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  task_id    uuid NOT NULL,
  user_id    uuid NOT NULL,
  work_date  date NOT NULL,
  hours      float8 NOT NULL CHECK (hours > 0 AND hours <= 24),
  note       text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (company_id, task_id) REFERENCES tasks (company_id, id) ON DELETE CASCADE,
  FOREIGN KEY (company_id, user_id) REFERENCES users (company_id, id)
);
CREATE INDEX time_logs_task ON time_logs (company_id, task_id);
SELECT app_enable_tenant_rls('time_logs');

CREATE TABLE timers (
  id         uuid PRIMARY KEY,
  company_id uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  task_id    uuid NOT NULL,
  user_id    uuid NOT NULL,
  started_at timestamptz NOT NULL DEFAULT now(),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (company_id, user_id),
  UNIQUE (company_id, task_id),
  FOREIGN KEY (company_id, task_id) REFERENCES tasks (company_id, id) ON DELETE CASCADE
);
SELECT app_enable_tenant_rls('timers');

-- Comments, revision history and progress check-ins of a task.
CREATE TABLE task_events (
  id         uuid PRIMARY KEY,
  company_id uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  task_id    uuid NOT NULL,
  kind       text NOT NULL CHECK (kind IN ('comment','history','checkin')),
  by_name    text NOT NULL,
  text       text NOT NULL DEFAULT '',
  data       jsonb NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (company_id, task_id) REFERENCES tasks (company_id, id) ON DELETE CASCADE
);
CREATE INDEX task_events_task ON task_events (company_id, task_id, created_at);
SELECT app_enable_tenant_rls('task_events');

CREATE TABLE task_files (
  id           uuid PRIMARY KEY,
  company_id   uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  task_id      uuid NOT NULL,
  name         text NOT NULL,
  size         bigint NOT NULL,
  from_id      uuid NOT NULL,
  to_id        uuid NOT NULL,
  note         text NOT NULL DEFAULT '',
  received_at  timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (company_id, task_id) REFERENCES tasks (company_id, id) ON DELETE CASCADE
);
CREATE INDEX task_files_task ON task_files (company_id, task_id);
SELECT app_enable_tenant_rls('task_files');

CREATE TABLE milestones (
  id         uuid PRIMARY KEY,
  company_id uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  project_id uuid NOT NULL,
  title      text NOT NULL,
  owner_id   uuid NOT NULL,
  due_date   date NOT NULL,
  stage      text NOT NULL DEFAULT 'Detailed design',
  status     text NOT NULL CHECK (status IN ('Planned','In progress','Complete')),
  task_ids   uuid[] NOT NULL DEFAULT '{}',
  criteria   text NOT NULL DEFAULT '',
  signed_by  text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (company_id, project_id) REFERENCES projects (company_id, id)
);
SELECT app_enable_tenant_rls('milestones');

CREATE TABLE risks (
  id          uuid PRIMARY KEY,
  company_id  uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  project_id  uuid NOT NULL,
  task_id     uuid,
  title       text NOT NULL,
  owner_id    uuid NOT NULL,
  due_date    date NOT NULL,
  category    text NOT NULL DEFAULT 'Design',
  probability int NOT NULL CHECK (probability BETWEEN 1 AND 5),
  impact      int NOT NULL CHECK (impact BETWEEN 1 AND 5),
  blocking    boolean NOT NULL DEFAULT false,
  status      text NOT NULL CHECK (status IN ('Open','Mitigating','Closed')),
  description text NOT NULL DEFAULT '',
  mitigation  text NOT NULL DEFAULT '',
  created_at  timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (company_id, project_id) REFERENCES projects (company_id, id),
  FOREIGN KEY (company_id, task_id) REFERENCES tasks (company_id, id)
);
SELECT app_enable_tenant_rls('risks');

CREATE TABLE change_requests (
  id            uuid PRIMARY KEY,
  company_id    uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  project_id    uuid NOT NULL,
  item_id       uuid NOT NULL,
  title         text NOT NULL,
  owner_id      uuid NOT NULL,
  due_date      date NOT NULL,
  from_rev      text NOT NULL,
  to_rev        text NOT NULL,
  priority      text NOT NULL DEFAULT 'Medium',
  cost          numeric(14,2) NOT NULL DEFAULT 0,
  days          int NOT NULL DEFAULT 0,
  reason        text NOT NULL,
  impact_text   text NOT NULL DEFAULT '',
  evidence      text NOT NULL DEFAULT '',
  status        text NOT NULL CHECK (status IN ('Draft','Submitted','Approved','Implementing','Closed','Rejected')),
  decided_by    text NOT NULL DEFAULT '',
  created_at    timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (company_id, project_id) REFERENCES projects (company_id, id),
  FOREIGN KEY (company_id, item_id) REFERENCES items (company_id, id)
);
SELECT app_enable_tenant_rls('change_requests');

CREATE TABLE documents (
  id          uuid PRIMARY KEY,
  company_id  uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  project_id  uuid NOT NULL,
  item_id     uuid,
  task_id     uuid,
  title       text NOT NULL,
  owner_id    uuid NOT NULL,
  type        text NOT NULL,
  number      text NOT NULL,
  rev         text NOT NULL,
  url         text NOT NULL,
  status      text NOT NULL CHECK (status IN ('Draft','Review','Approved','Obsolete')),
  notes       text NOT NULL DEFAULT '',
  reviewed_by text NOT NULL DEFAULT '',
  created_at  timestamptz NOT NULL DEFAULT now(),
  UNIQUE (company_id, project_id, number, rev),
  FOREIGN KEY (company_id, project_id) REFERENCES projects (company_id, id),
  FOREIGN KEY (company_id, item_id) REFERENCES items (company_id, id),
  FOREIGN KEY (company_id, task_id) REFERENCES tasks (company_id, id)
);
SELECT app_enable_tenant_rls('documents');

CREATE TABLE templates (
  id          uuid PRIMARY KEY,
  company_id  uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  name        text NOT NULL,
  type        text NOT NULL CHECK (type IN ('General','Design')),
  estimate    float8 NOT NULL,
  duration    int NOT NULL CHECK (duration BETWEEN 1 AND 365),
  approval    boolean NOT NULL DEFAULT true,
  description text NOT NULL DEFAULT '',
  acceptance  text NOT NULL DEFAULT '',
  checks      text[] NOT NULL DEFAULT '{}',
  created_at  timestamptz NOT NULL DEFAULT now(),
  UNIQUE (company_id, id)
);
CREATE UNIQUE INDEX templates_name ON templates (company_id, lower(name));
SELECT app_enable_tenant_rls('templates');

CREATE TABLE recurring (
  id            uuid PRIMARY KEY,
  company_id    uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  name          text NOT NULL,
  template_id   uuid NOT NULL,
  project_id    uuid NOT NULL,
  owner_id      uuid NOT NULL,
  reviewer_id   uuid,
  next_date     date NOT NULL,
  interval_days int NOT NULL CHECK (interval_days BETWEEN 1 AND 365),
  allow_overlap boolean NOT NULL DEFAULT false,
  active        boolean NOT NULL DEFAULT true,
  last_task_id  uuid,
  last_run      date,
  error         text NOT NULL DEFAULT '',
  created_at    timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (company_id, template_id) REFERENCES templates (company_id, id),
  FOREIGN KEY (company_id, project_id) REFERENCES projects (company_id, id)
);
SELECT app_enable_tenant_rls('recurring');

CREATE TABLE saved_views (
  id         uuid PRIMARY KEY,
  company_id uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  user_id    uuid NOT NULL,
  name       text NOT NULL,
  config     jsonb NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now()
);
SELECT app_enable_tenant_rls('saved_views');

CREATE TABLE chat_messages (
  id         uuid PRIMARY KEY,
  company_id uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  project_id uuid NOT NULL,
  task_id    uuid,
  reply_to   uuid,
  user_id    uuid NOT NULL,
  by_name    text NOT NULL,
  text       text NOT NULL DEFAULT '',
  images     jsonb NOT NULL DEFAULT '[]',
  deleted    boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (company_id, project_id) REFERENCES projects (company_id, id),
  FOREIGN KEY (company_id, task_id) REFERENCES tasks (company_id, id)
);
CREATE INDEX chat_messages_project ON chat_messages (company_id, project_id, created_at);
SELECT app_enable_tenant_rls('chat_messages');

CREATE TABLE notifications (
  id         uuid PRIMARY KEY,
  company_id uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  dedup_key  text NOT NULL,
  task_id    uuid NOT NULL,
  user_id    uuid NOT NULL,
  kind       text NOT NULL,
  code       text NOT NULL,
  message    text NOT NULL,
  read       boolean NOT NULL DEFAULT false,
  delivery   text NOT NULL DEFAULT 'In-app only',
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (company_id, dedup_key),
  FOREIGN KEY (company_id, task_id) REFERENCES tasks (company_id, id) ON DELETE CASCADE
);
CREATE INDEX notifications_user ON notifications (company_id, user_id, created_at DESC);
SELECT app_enable_tenant_rls('notifications');

CREATE TABLE activity (
  id         uuid PRIMARY KEY,
  company_id uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  by_name    text NOT NULL,
  action     text NOT NULL,
  ref        text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX activity_recent ON activity (company_id, created_at DESC);
SELECT app_enable_tenant_rls('activity');

-- +goose Down
DROP TABLE activity, notifications, chat_messages, saved_views, recurring, templates, documents,
  change_requests, risks, milestones, task_files, task_events, timers, time_logs, tasks, items, projects;
