import { downloadCSV } from '@/lib/export';
import type { Model } from '@/lib/model';
import type { Task } from '@/types';

export function exportTasksCSV(m: Model, tasks: Task[]) {
  downloadCSV(
    [
      ['Task code', 'Title', 'Project', 'Type', 'Item', 'Owner', 'Reviewer', 'Priority', 'Status', 'Start', 'Due', 'Revision', 'Estimated hours', 'Logged hours', 'Approval', 'Predecessors', 'Parent task', 'Baseline due', 'Progress %', 'Created', 'First started', 'Completed', 'Last updated'],
      ...tasks.map((t) => [
        t.code, t.title, m.projectName(t.project_id), t.type, m.itemName(t.item_id), m.userName(t.owner_id), m.userName(t.reviewer_id), t.priority, t.status,
        t.start_date, t.due_date, t.rev, t.estimate, t.actual, t.approved_rev === t.rev ? 'Approved' : t.approval ? 'Pending' : 'Not required',
        t.deps.map(m.taskName).join('; '), t.parent_id ? m.taskName(t.parent_id) : '', t.baseline_due, t.progress, t.created_at, t.started_at ?? '', t.completed_at ?? '', t.updated_at,
      ]),
    ],
    'RHAI_Engineering_Tasks.csv',
  );
}
