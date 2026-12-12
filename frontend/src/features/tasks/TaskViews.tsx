// Task list, my work, approvals and the delivery tracker.
import { Modal } from '@/components/dialog';
import { Field, num, options, Select, text, TextArea } from '@/components/fields';
import { Actions, Bar, Btn, Note, Table, Tag } from '@/components/ui';
import { PRIORITIES } from '@/config/navigation';
import { chooseFile, downloadCSV, parseCSV, paragraph, printReport, tableHTML } from '@/lib/export';
import { addDays, daysBetween, shortTime, useModel, type Model } from '@/lib/model';
import { openDialog, ui } from '@/lib/uiStore';
import { http } from '@/services/apiClient';
import { taskApi } from '@/services/task.service';
import type { Task } from '@/types';
import { exportTasksCSV } from './csv';
import { RowActions } from './RowActions';
import { openDetail } from './TaskDetail';
import { FromTemplateDialog } from './TaskDialogs';
import { Filters, TaskTable, useFiltered } from './TaskTable';

const RANK: Record<string, number> = { Critical: 0, High: 1, Medium: 2, Low: 3 };

function useSorted(m: Model): Task[] {
  const tasks = useFiltered();
  const due = ui((s) => s.due);
  const sort = ui((s) => s.sort);
  const byDue = (a: Task, b: Task) => a.due_date.localeCompare(b.due_date) || a.code.localeCompare(b.code);
  const keep: Record<string, (t: Task) => boolean> = {
    overdue: m.overdue,
    week: (t) => t.status !== 'Done' && t.due_date >= m.today && t.due_date <= addDays(m.today, 6),
    'unassigned-review': (t) => t.approval && !t.reviewer_id,
    blocked: (t) => t.status === 'Blocked',
  };
  const compare: Record<string, (a: Task, b: Task) => number> = {
    due: byDue,
    priority: (a, b) => (RANK[a.priority] ?? 4) - (RANK[b.priority] ?? 4) || byDue(a, b),
    owner: (a, b) => m.userName(a.owner_id).localeCompare(m.userName(b.owner_id)) || byDue(a, b),
    updated: (a, b) => b.updated_at.localeCompare(a.updated_at),
    progress: (a, b) => b.progress - a.progress,
  };
  return [...(due ? tasks.filter(keep[due]!) : tasks)].sort(compare[sort] ?? byDue);
}

function BulkDialog() {
  const m = useModel();
  const chosen = ui((s) => s.chosen);
  if (!chosen.size) return <Modal title="Bulk update">Select one or more tasks.</Modal>;
  return (
    <Modal
      title={`Bulk update · ${chosen.size} tasks`}
      onSubmit={async (f) => {
        await taskApi.bulk({
          ids: [...chosen],
          owner_id: text(f, 'owner') || null,
          priority: text(f, 'priority'),
          shift: Math.round(num(f, 'shift')),
          status: text(f, 'status'),
          reason: text(f, 'reason'),
        });
        ui.setState({ chosen: new Set() });
      }}
    >
      <p>All selected tasks are validated together. Completed tasks, released items and closed projects cannot be changed here.</p>
      <div className="egrid">
        <Select label="Reassign owner" name="owner" list={m.activeUsers} empty="Keep current owners" />
        <Select label="Priority" name="priority" list={PRIORITIES} empty="Keep current priority" />
        <label>
          Shift start and due dates by calendar days
          <input name="shift" type="number" min={-365} max={365} step={1} defaultValue={0} required />
        </label>
        <Select label="Status" name="status" list={['Backlog', 'Blocked']} empty="Keep current status" />
        <TextArea label="Reason / planning note (required)" name="reason" required />
      </div>
    </Modal>
  );
}

function SaveViewDialog() {
  return (
    <Modal
      title="Save task view"
      onSubmit={(f) => {
        const { filter, sort, due } = ui.getState();
        return http.post('/views', { name: text(f, 'name'), config: { ...filter, sort, due } });
      }}
    >
      <div className="egrid">
        <Field label="View name" name="name" required />
      </div>
    </Modal>
  );
}

const IMPORT_COLUMNS = ['title', 'project code', 'owner', 'reviewer', 'start', 'due', 'estimate'];

function importCSV() {
  chooseFile('.csv,text/csv', async (file) => {
    try {
      if (file.size > 800_000) throw new Error('Use a CSV smaller than 800 KB.');
      const rows = parseCSV(await file.text());
      if (rows.length < 2 || rows.length > 501) throw new Error('Use 1–500 task rows plus a header.');
      const header = rows.shift()!.map((x) => x.trim().toLowerCase());
      if (IMPORT_COLUMNS.some((k) => !header.includes(k))) throw new Error(`Required columns: ${IMPORT_COLUMNS.join(', ')}. Optional: priority, description.`);
      const preview = rows.map((row, i) => {
        if (row.length !== header.length) throw new Error(`Row ${i + 2} has the wrong number of columns.`);
        const x = Object.fromEntries(header.map((k, n) => [k, row[n]!.trim()]));
        return {
          title: x.title!, project_code: x['project code']!, owner: x.owner!, reviewer: x.reviewer!, start: x.start!, due: x.due!,
          estimate: Number(x.estimate), priority: x.priority ?? '', description: x.description ?? '',
        };
      });
      openDialog(
        <Modal
          title={`Review CSV import · ${preview.length} new tasks`}
          onSubmit={(f) => {
            if (text(f, 'confirm') !== 'IMPORT') throw new Error('Type IMPORT exactly.');
            return taskApi.importRows({ file_name: file.name, rows: preview });
          }}
          submitLabel="Import tasks"
        >
          <p>New General tasks start in Backlog with review required. Existing records are not replaced. Any invalid row cancels the whole import.</p>
          <Table
            headers={['Title', 'Project', 'Owner / reviewer', 'Start → due', 'Hours']}
            rows={preview.slice(0, 20).map((x, i) => ({
              key: String(i),
              cells: [x.title, x.project_code, `${x.owner} / ${x.reviewer}`, `${x.start} → ${x.due}`, x.estimate],
            }))}
          />
          {preview.length > 20 && <p>Showing the first 20 rows.</p>}
          <label>
            Type IMPORT to confirm
            <input name="confirm" required autoComplete="off" />
          </label>
        </Modal>,
      );
    } catch (e) {
      alert('Import cancelled: ' + (e as Error).message);
    }
  });
}

export function TasksView() {
  const m = useModel();
  const sorted = useSorted(m);
  const { size, page, chosen, sort, due, filter } = ui();
  const pages = Math.max(1, Math.ceil(sorted.length / size));
  const current = Math.min(page, pages - 1);
  const subset = sorted.slice(current * size, (current + 1) * size);

  const toggle = (ids: string[], on: boolean) => {
    const next = new Set(chosen);
    ids.forEach((id) => (on ? next.add(id) : next.delete(id)));
    ui.setState({ chosen: next });
  };
  const csvSample = () =>
    downloadCSV(
      [
        ['Title', 'Project code', 'Owner', 'Reviewer', 'Start', 'Due', 'Estimate', 'Priority', 'Description'],
        ['Weekly design review', m.projects[0]?.code ?? 'PROJECT-CODE', m.activeUsers[0]?.name ?? '', m.me.name, m.today, addDays(m.today, 3), 4, 'High', 'Review open design actions'],
      ],
      'RHAI_Task_Import_Template.csv',
    );
  const print = () =>
    printReport(
      paragraph('RHAI Task Manager · Task Report', 'h1') +
        paragraph(`${m.today} · ${m.me.company_code}`) +
        tableHTML(
          ['Task', 'Project', 'Owner', 'Status', 'Due', 'Hours'],
          sorted.map((t) => [`${t.code} · ${t.title}`, m.projectName(t.project_id), m.userName(t.owner_id), t.status, t.due_date, `${t.actual.toFixed(1)} / ${t.estimate}`]),
        ),
    );

  return (
    <>
      <Filters />
      <div className="planning-tools">
        <div className="eactions">
          {m.manager && (
            <>
              <Btn className="primary" onClick={() => openDialog(<BulkDialog />)}>Bulk update selected</Btn>
              <Btn onClick={importCSV}>Import tasks CSV</Btn>
              <Btn onClick={csvSample}>CSV template</Btn>
            </>
          )}
          <Btn onClick={() => exportTasksCSV(m, sorted)}>Export Excel CSV</Btn>
          <Btn onClick={print}>Print / PDF</Btn>
          <Btn onClick={() => openDialog(<SaveViewDialog />)}>Save this view</Btn>
          {m.manager && <Btn onClick={() => openDialog(<FromTemplateDialog />)}>New from template</Btn>}
          <span className="chipcount">{chosen.size} selected</span>
        </div>
        <div className="efilters">
          <select aria-label="Sort tasks" value={sort} onChange={(e) => ui.setState({ sort: e.target.value, page: 0 })}>
            {options([
              { id: 'due', name: 'Sort: due date' },
              { id: 'priority', name: 'Sort: priority' },
              { id: 'owner', name: 'Sort: owner' },
              { id: 'updated', name: 'Sort: recent update' },
              { id: 'progress', name: 'Sort: progress' },
            ])}
          </select>
          <select aria-label="Quick task filter" value={due} onChange={(e) => ui.setState({ due: e.target.value, page: 0 })}>
            <option value="">All due dates</option>
            {options([
              { id: 'overdue', name: 'Overdue' },
              { id: 'week', name: 'Due in next 7 days' },
              { id: 'blocked', name: 'Blocked' },
              { id: 'unassigned-review', name: 'Reviewer missing' },
            ])}
          </select>
          <select
            aria-label="Saved views"
            value=""
            onChange={(e) => {
              const v = m.views.find((x) => x.id === e.target.value);
              if (!v) return;
              const { sort: s, due: d, ...f } = v.config;
              ui.setState({ filter: { ...filter, ...f }, sort: s || 'due', due: d, page: 0 });
            }}
          >
            <option value="">Open saved view…</option>
            {options(m.views)}
          </select>
          <select aria-label="Rows per page" value={size} onChange={(e) => ui.setState({ size: Number(e.target.value), page: 0 })}>
            {options(['10', '25', '50', '100'])}
          </select>
          <Btn onClick={() => ui.setState({ chosen: new Set() })}>Clear selection</Btn>
        </div>
      </div>
      <Table
        headers={[
          <input
            type="checkbox"
            aria-label="Select visible tasks"
            checked={subset.length > 0 && subset.every((t) => chosen.has(t.id))}
            onChange={(e) => toggle(subset.map((t) => t.id), e.target.checked)}
          />,
          'Task / deliverable', 'Owner / project', 'Progress', 'Due / priority', 'Status', 'Action',
        ]}
        rows={subset.map((t) => ({
          key: t.id,
          cells: [
            <input type="checkbox" aria-label={'Select ' + t.code} checked={chosen.has(t.id)} onChange={(e) => toggle([t.id], e.target.checked)} />,
            <>
              <b>{t.code} · {t.title}</b>
              <br />
              <small className="muted">{t.type}{t.tags ? ' · ' + t.tags : ''}</small>
            </>,
            <>
              {m.userName(t.owner_id)}
              <br />
              <small>{m.projectName(t.project_id)}</small>
            </>,
            <>
              <Bar pct={t.progress} />
              {t.progress}% · {t.actual.toFixed(1)}/{t.estimate}h
            </>,
            <>
              <span className={m.overdue(t) ? 'danger' : ''}>{t.due_date}</span>
              <br />
              <Tag>{t.priority}</Tag>
            </>,
            <Tag>{t.status}</Tag>,
            <RowActions task={t} />,
          ],
        }))}
      />
      <div className="pager">
        <span>
          {sorted.length ? current * size + 1 : 0}–{Math.min((current + 1) * size, sorted.length)} of {sorted.length} tasks
        </span>
        <div>
          <Btn disabled={current === 0} onClick={() => ui.setState({ page: current - 1 })}>← Previous</Btn>
          <Btn disabled={current >= pages - 1} onClick={() => ui.setState({ page: current + 1 })}>Next →</Btn>
        </div>
        <span>Page {current + 1} / {pages}</span>
      </div>
    </>
  );
}

export function MyTasksView() {
  const m = useModel();
  const filter = ui((s) => s.filter);
  return (
    <>
      <Note>Assigned to {m.me.name}. Use Tasks to inspect the broader team plan.</Note>
      <Filters />
      <TaskTable tasks={m.tasks.filter(m.matches({ ...filter, owner: m.me.id }))} />
    </>
  );
}

export function ApprovalsView() {
  const m = useModel();
  return (
    <>
      <Note>Tasks waiting for review. The assigned reviewer or a manager can approve; task owners cannot approve their own work.</Note>
      <TaskTable tasks={m.tasks.filter((t) => t.status === 'Review' && (m.manager || t.reviewer_id === m.me.id))} />
    </>
  );
}

export function TrackerView() {
  const m = useModel();
  const tasks = useFiltered();
  const delay = (t: Task) => {
    if (t.status !== 'Done') return Math.max(0, daysBetween(t.due_date, m.today));
    return t.completed_at ? Math.max(0, daysBetween(t.due_date, t.completed_at.slice(0, 10))) : null;
  };
  const headers = ['Task / owner', 'Baseline → current due', 'Progress', 'Effort · plan / actual', 'Delay / variance', 'Last updated'];
  const print = () =>
    printReport(
      paragraph('RHAI Task Manager · Delivery tracking', 'h1') +
        paragraph(`${m.today} · ${m.me.company_code}`) +
        tableHTML(
          headers,
          tasks.map((t) => [
            `${t.code} · ${t.title} (${m.userName(t.owner_id)}, ${t.status})`, `${t.baseline_due} → ${t.due_date}`, t.progress + '%',
            `${t.estimate}h / ${t.actual.toFixed(1)}h`, delay(t) === null ? 'Unknown' : delay(t) + ' days late', shortTime(t.updated_at),
          ]),
        ),
    );
  return (
    <>
      <Actions>
        <Btn onClick={print}>Print / Save tracking PDF</Btn>
        <Btn onClick={() => exportTasksCSV(m, tasks)}>Export detailed CSV</Btn>
      </Actions>
      <Filters />
      <Table
        headers={[...headers, 'Action']}
        rows={tasks.map((t) => {
          const late = delay(t);
          const variance = daysBetween(t.baseline_due, t.due_date);
          return {
            key: t.id,
            cells: [
              <>
                <b>{t.code} · {t.title}</b>
                <br />
                {m.userName(t.owner_id)}
                <br />
                <Tag>{t.status}</Tag>
              </>,
              <>
                {t.baseline_due}
                <br />→ {t.due_date}
              </>,
              <>
                <Bar pct={t.progress} />
                {t.progress}%
              </>,
              <>
                {t.estimate}h / {t.actual.toFixed(1)}h
                <br />
                <small>{Math.max(0, t.estimate - t.actual).toFixed(1)}h remaining estimate</small>
              </>,
              <>
                <span className={late ? 'danger' : ''}>{late === null ? 'Completion date unavailable' : late + ' days late'}</span>
                <br />
                <small>Due-date change: {variance > 0 ? '+' : ''}{variance}d</small>
              </>,
              shortTime(t.updated_at),
              <Btn onClick={() => openDetail(t.id)}>Track</Btn>,
            ],
          };
        })}
      />
      <Note>Baseline due date is captured when the task is created. Delays are calendar days. Progress comes from checklist completion, or the reported progress when no checklist exists.</Note>
    </>
  );
}
