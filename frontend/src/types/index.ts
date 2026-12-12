// Mirrors the API (backend/internal/modules/*). snake_case as sent.
export type Role = 'admin' | 'manager' | 'engineer' | 'super_admin';
export type Status = 'Backlog' | 'In progress' | 'Review' | 'Blocked' | 'Done';

export interface Me {
  id: string;
  name: string;
  email: string;
  role: Role;
  platform: boolean;
  company_code: string;
  company_name: string;
}

export interface User {
  id: string;
  name: string;
  email: string;
  role: Role;
  department: string;
  phone: string;
  notify_email: boolean;
  status: 'Active' | 'Inactive';
  capacity: number;
}

export interface Project {
  id: string;
  code: string;
  name: string;
  owner_id: string;
  customer: string;
  phase: string;
  start_date: string;
  due_date: string;
  budget: number;
  rate: number;
  description: string;
  acceptance: string;
  version: number;
}

export interface ItemDetails {
  material: string;
  drawing: string;
  source: string;
  process: string;
  tolerance: string;
  finish: string;
  weight: number;
  cost: number;
  supplier: string;
  inspection: string;
  notes: string;
}

export interface Item {
  id: string;
  project_id: string;
  parent_id: string | null;
  code: string;
  name: string;
  type: 'Part' | 'Assembly';
  qty: number;
  unit: string;
  rev: string;
  status: string;
  details: ItemDetails;
  version: number;
}

export interface CheckIn {
  at: string;
  by: string;
  confidence: string;
  done: string;
  next: string;
  blocker: string;
}

export interface Task {
  id: string;
  code: string;
  title: string;
  project_id: string;
  item_id: string | null;
  parent_id: string | null;
  type: string;
  owner_id: string;
  reviewer_id: string | null;
  status: Status;
  priority: string;
  start_date: string;
  due_date: string;
  baseline_due: string;
  estimate: number;
  progress_pct: number;
  rev: string;
  url: string;
  approval: boolean;
  approved_rev: string;
  approved_by: string;
  stage: string;
  discipline: string;
  tags: string;
  description: string;
  acceptance: string;
  blocker: string;
  rework_hold: boolean;
  checks: { text: string; done: boolean }[];
  deps: string[];
  version: number;
  created_at: string;
  updated_at: string;
  started_at: string | null;
  completed_at: string | null;
  status_at: string;
  actual: number;
  progress: number;
  gate: string[];
  check_in: CheckIn | null;
}

export interface TimeLog {
  id: string;
  task_id: string;
  user_id: string;
  date: string;
  hours: number;
  note: string;
}

export interface Timer {
  id: string;
  task_id: string;
  user_id: string;
  started_at: string;
}

export interface Milestone {
  id: string;
  project_id: string;
  title: string;
  owner_id: string;
  due_date: string;
  stage: string;
  status: string;
  task_ids: string[];
  criteria: string;
}

export interface Risk {
  id: string;
  project_id: string;
  task_id: string | null;
  title: string;
  owner_id: string;
  due_date: string;
  category: string;
  probability: number;
  impact: number;
  blocking: boolean;
  status: string;
  description: string;
  mitigation: string;
}

export interface Change {
  id: string;
  project_id: string;
  item_id: string;
  title: string;
  owner_id: string;
  due_date: string;
  from_rev: string;
  to_rev: string;
  priority: string;
  cost: number;
  days: number;
  reason: string;
  impact_text: string;
  evidence: string;
  status: string;
}

export interface Doc {
  id: string;
  project_id: string;
  item_id: string | null;
  task_id: string | null;
  title: string;
  owner_id: string;
  type: string;
  number: string;
  rev: string;
  url: string;
  status: string;
  notes: string;
}

export interface Template {
  id: string;
  name: string;
  type: string;
  estimate: number;
  duration: number;
  approval: boolean;
  description: string;
  acceptance: string;
  checks: string[];
}

export interface Recurring {
  id: string;
  name: string;
  template_id: string;
  project_id: string;
  owner_id: string;
  next_date: string;
  interval_days: number;
  allow_overlap: boolean;
  active: boolean;
  last_task_id: string | null;
  error: string;
}

export interface ViewConfig {
  q: string;
  project: string;
  owner: string;
  status: string;
  type: string;
  sort: string;
  due: string;
}

export interface Notification {
  id: string;
  task_id: string;
  user_id: string;
  kind: string;
  code: string;
  message: string;
  read: boolean;
  delivery: string;
  at: string;
}

export interface Settings {
  automation: {
    enabled: boolean;
    auto_start: boolean;
    auto_review: boolean;
    auto_complete: boolean;
    due_soon: number;
    escalate_days: number;
  };
  tracking: { review_hours: number; stale_days: number; wip: number };
}

export interface Workspace {
  today: string;
  settings: Settings;
  users: User[];
  projects: Project[];
  items: Item[];
  tasks: Task[];
  logs: TimeLog[];
  timers: Timer[];
  milestones: Milestone[];
  risks: Risk[];
  changes: Change[];
  documents: Doc[];
  templates: Template[];
  recurring: Recurring[];
  views: { id: string; name: string; config: ViewConfig }[];
  notifications: Notification[];
  activity: { id: string; by: string; action: string; ref: string; at: string }[];
}

export interface TaskEvent {
  id: string;
  kind: 'comment' | 'history' | 'checkin';
  by: string;
  text: string;
  at: string;
}

export interface TaskFile {
  id: string;
  name: string;
  size: number;
  from_id: string;
  to_id: string;
  note: string;
  received_at: string | null;
  at: string;
}

export interface ChatMessage {
  id: string;
  project_id: string;
  task_id: string | null;
  reply_to: string | null;
  user_id: string;
  by: string;
  text: string;
  images: { name: string }[];
  deleted: boolean;
  at: string;
}

export interface Company {
  id: string;
  code: string;
  name: string;
  status: 'active' | 'suspended';
  max_users: number;
  users: number;
  created_at: string;
}
