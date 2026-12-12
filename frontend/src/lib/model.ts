// Read-only helpers over the workspace, shared by every screen.
import { createContext, useContext } from 'react';
import type { Me, Project, Task, Workspace } from '@/types';
import type { Filter } from './uiStore';

export const DAY = 86_400_000;
export const daysBetween = (a: string, b: string) => Math.round((Date.parse(b) - Date.parse(a)) / DAY);
export const addDays = (iso: string, n: number) => new Date(Date.parse(iso + 'T12:00:00Z') + n * DAY).toISOString().slice(0, 10);
export const money = (n: number) => '₹ ' + Number(n || 0).toLocaleString('en-IN', { maximumFractionDigits: 0 });
export const shortTime = (s: string | null | undefined) =>
  s ? new Date(s).toLocaleString('en-IN', { dateStyle: 'medium', timeStyle: 'short' }) : 'Not recorded';

export function createModel(ws: Workspace, me: Me) {
  const users = new Map(ws.users.map((u) => [u.id, u]));
  const projects = new Map(ws.projects.map((p) => [p.id, p]));
  const items = new Map(ws.items.map((i) => [i.id, i]));
  const tasks = new Map(ws.tasks.map((t) => [t.id, t]));
  const manager = me.role === 'admin' || me.role === 'manager';
  const today = ws.today;

  const userName = (id: string | null | undefined) => (id && users.get(id)?.name) || '—';
  const projectName = (id: string | null | undefined) => (id && projects.get(id)?.name) || '—';
  const itemName = (id: string | null | undefined) => {
    const i = id ? items.get(id) : undefined;
    return i ? `${i.code} · ${i.name}` : '—';
  };
  const taskName = (id: string) => tasks.get(id)?.title ?? 'Missing task';
  const overdue = (t: Task) => t.status !== 'Done' && t.due_date < today;
  const activeUsers = ws.users.filter((u) => u.status === 'Active');

  const matches = (f: Filter) => (t: Task) =>
    (!f.q || [t.title, t.code, userName(t.owner_id), itemName(t.item_id), t.tags].join(' ').toLowerCase().includes(f.q.toLowerCase())) &&
    (!f.project || t.project_id === f.project) &&
    (!f.owner || t.owner_id === f.owner) &&
    (!f.status || t.status === f.status) &&
    (!f.type || t.type === f.type);

  const summary = (p: Project) => {
    const ts = ws.tasks.filter((t) => t.project_id === p.id);
    const done = ts.filter((t) => t.status === 'Done').length;
    const estimated = ts.reduce((n, t) => n + t.estimate, 0);
    const logged = ts.reduce((n, t) => n + t.actual, 0);
    return { tasks: ts, done, estimated, logged, cost: logged * p.rate, percent: ts.length ? Math.round((done / ts.length) * 100) : 0 };
  };

  const health = (p: Project) => {
    const s = summary(p);
    const late = s.tasks.filter(overdue).length;
    const blocked = s.tasks.filter((t) => t.status === 'Blocked').length;
    const complete = s.tasks.length > 0 && s.done === s.tasks.length;
    return {
      ...s,
      late,
      blocked,
      label: complete ? 'Complete' : late ? 'Delayed' : blocked ? 'At risk' : 'On track',
      color: complete ? '#26a27e' : late ? '#df5362' : blocked ? '#cb8b22' : '#2377c8',
    };
  };

  return {
    ...ws,
    me,
    manager,
    activeUsers,
    user: (id: string) => users.get(id),
    project: (id: string) => projects.get(id),
    item: (id: string | null) => (id ? items.get(id) : undefined),
    task: (id: string) => tasks.get(id),
    userName,
    projectName,
    itemName,
    taskName,
    overdue,
    matches,
    summary,
    health,
    canEdit: (t: Task) => manager || t.owner_id === me.id,
    /** Managers see everything; others their own work and reviews. */
    roleTasks: manager ? ws.tasks : ws.tasks.filter((t) => t.owner_id === me.id || t.reviewer_id === me.id),
    timerOn: (taskId: string) => ws.timers.find((x) => x.task_id === taskId),
  };
}

export type Model = ReturnType<typeof createModel>;
export const ModelContext = createContext<Model | null>(null);
export function useModel(): Model {
  const m = useContext(ModelContext);
  if (!m) throw new Error('workspace not loaded');
  return m;
}
