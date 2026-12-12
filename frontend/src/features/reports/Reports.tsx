// Reports, timesheets and the activity log.
import { Actions, Btn, Note, Table } from '@/components/ui';
import { exportTasksCSV } from '@/features/tasks/csv';
import { Filters, TaskTable, useFiltered } from '@/features/tasks/TaskTable';
import { download, downloadCSV, paragraph, printReport, tableHTML } from '@/lib/export';
import { shortTime, useModel } from '@/lib/model';
import { ui } from '@/lib/uiStore';

export function ReportsView() {
  const m = useModel();
  const tasks = useFiltered();
  const owners = [...new Set(tasks.map((t) => t.owner_id))].map((id) => {
    const mine = tasks.filter((t) => t.owner_id === id);
    return {
      id,
      row: [
        m.userName(id), mine.length, mine.filter((t) => t.status === 'Done').length, mine.filter(m.overdue).length,
        mine.reduce((n, t) => n + t.estimate, 0).toFixed(1), mine.reduce((n, t) => n + t.actual, 0).toFixed(1),
      ],
    };
  });
  const headers = ['Owner', 'Tasks', 'Done', 'Overdue', 'Estimated hours', 'Logged hours'];
  const print = () =>
    printReport(
      paragraph('RHAI Task Manager · Task Report', 'h1') +
        paragraph(`${m.today} · ${m.me.company_code}`) +
        tableHTML(headers, owners.map((o) => o.row)) +
        paragraph('Task register', 'h2') +
        tableHTML(['Task', 'Project', 'Owner', 'Status', 'Due'], tasks.map((t) => [`${t.code} · ${t.title}`, m.projectName(t.project_id), m.userName(t.owner_id), t.status, t.due_date])),
    );
  const backup = () => {
    const { projects, items, tasks: all, logs, milestones, risks, changes, documents, templates, recurring, users, activity } = m;
    const data = { users, projects, items, tasks: all, logs, milestones, risks, changes, documents, templates, recurring, activity };
    download(
      JSON.stringify({ format: 'RHAI Task Manager', company: m.me.company_code, exported: new Date().toISOString(), data }, null, 2),
      `RHAI_Engineering_Backup_${m.today}.json`,
      'application/json',
    );
  };
  return (
    <>
      <Filters />
      <Actions>
        <Btn onClick={() => exportTasksCSV(m, tasks)}>Export tasks CSV</Btn>
        <Btn onClick={print}>Print / Save PDF</Btn>
        {m.manager && <Btn onClick={backup}>Download engineering backup</Btn>}
      </Actions>
      <Note>Reports use the task filters above. The JSON download is a copy of this company’s engineering records for your own files.</Note>
      <Table headers={headers} rows={owners.map((o) => ({ key: o.id, cells: o.row }))} />
      <h3>Task register</h3>
      <TaskTable tasks={tasks} />
    </>
  );
}

export function TimesheetsView() {
  const m = useModel();
  const from = ui((s) => s.from);
  const to = ui((s) => s.to);
  const logs = m.logs
    .filter((l) => (m.manager || l.user_id === m.me.id) && (!from || l.date >= from) && (!to || l.date <= to))
    .sort((a, b) => b.date.localeCompare(a.date));
  const exportCSV = () =>
    downloadCSV(
      [
        ['Date', 'Team member', 'Task', 'Project', 'Hours', 'Work performed'],
        ...logs.map((l) => [l.date, m.userName(l.user_id), m.task(l.task_id)?.code, m.projectName(m.task(l.task_id)?.project_id), l.hours, l.note]),
      ],
      'RHAI_Timesheets.csv',
    );
  return (
    <>
      <div className="efilters">
        <label>
          From <input type="date" value={from} max={to || undefined} onChange={(e) => ui.setState({ from: e.target.value })} />
        </label>
        <label>
          To <input type="date" value={to} min={from || undefined} onChange={(e) => ui.setState({ to: e.target.value })} />
        </label>
        <span className="etag">{logs.reduce((n, l) => n + l.hours, 0).toFixed(2)} hours in period</span>
      </div>
      <Actions>
        <Btn onClick={exportCSV}>Export time CSV</Btn>
      </Actions>
      <Table
        headers={['Date', 'Team member', 'Task / project', 'Hours', 'Work performed']}
        rows={logs.map((l) => {
          const t = m.task(l.task_id);
          return {
            key: l.id,
            cells: [
              l.date,
              m.userName(l.user_id),
              <>
                {t ? `${t.code} · ${t.title}` : '—'}
                <br />
                {m.projectName(t?.project_id)}
              </>,
              l.hours.toFixed(2),
              l.note,
            ],
          };
        })}
      />
    </>
  );
}

export function ActivityView() {
  const m = useModel();
  return (
    <Table headers={['Date / time', 'User', 'Action', 'Reference']} rows={m.activity.map((a) => ({ key: a.id, cells: [shortTime(a.at), a.by, a.action, a.ref] }))} />
  );
}
