// Tracking insights, weekly workload and the seven-day capacity grid.
import { Modal } from '@/components/dialog';
import { Field, num } from '@/components/fields';
import { Actions, Btn, Note, Table, Tag } from '@/components/ui';
import { STATUSES } from '@/config/navigation';
import { CheckInDialog } from '@/features/tasks/TaskDialogs';
import { openDetail } from '@/features/tasks/TaskDetail';
import { Filters, useFiltered } from '@/features/tasks/TaskTable';
import { downloadCSV } from '@/lib/export';
import { addDays, daysBetween, useModel, type Model } from '@/lib/model';
import { openDialog } from '@/lib/uiStore';
import { planningApi, teamApi } from '@/services/planning.service';
import type { Task } from '@/types';

function ThresholdsForm() {
  const m = useModel();
  const r = m.settings.tracking;
  return (
    <Modal
      title="Tracking thresholds"
      onSubmit={(f) =>
        planningApi.saveSettings({
          automation: m.settings.automation,
          tracking: { review_hours: Math.round(num(f, 'review_hours')), stale_days: Math.round(num(f, 'stale_days')), wip: Math.round(num(f, 'wip')) },
        })
      }
    >
      <div className="egrid">
        <Field label="Review SLA (calendar hours)" name="review_hours" type="number" step={1} defaultValue={r.review_hours} required />
        <Field label="Stale after calendar days" name="stale_days" type="number" step={1} defaultValue={r.stale_days} required />
        <Field label="WIP warning per owner" name="wip" type="number" step={1} defaultValue={r.wip} required />
      </div>
    </Modal>
  );
}

const statusHours = (t: Task) => Math.max(0, (Date.now() - Date.parse(t.status_at)) / 3_600_000);

/** Open tasks that directly or indirectly wait for this one. */
function downstream(m: Model, id: string): number {
  const found = new Set<string>();
  const queue = [id];
  while (queue.length) {
    const next = queue.shift()!;
    for (const t of m.tasks)
      if (t.id !== id && t.deps.includes(next) && !found.has(t.id)) {
        found.add(t.id);
        queue.push(t.id);
      }
  }
  return [...found].filter((x) => m.task(x)?.status !== 'Done').length;
}

export function InsightsView() {
  const m = useModel();
  const tasks = useFiltered();
  const r = m.settings.tracking;
  const open = tasks.filter((t) => t.status !== 'Done');
  const review = open.filter((t) => t.status === 'Review' && statusHours(t) >= r.review_hours);
  const stale = open.filter((t) => (Date.now() - Date.parse(t.check_in?.at ?? t.updated_at)) / 86_400_000 >= r.stale_days);
  const done = tasks.filter((t) => t.status === 'Done' && t.started_at && t.completed_at && t.completed_at >= t.started_at);
  const cycle = done.length ? done.reduce((n, t) => n + (Date.parse(t.completed_at!) - Date.parse(t.started_at!)) / 86_400_000, 0) / done.length : null;
  const slip = (t: Task) => daysBetween(t.baseline_due, t.due_date);
  const owners = [...new Set(tasks.map((t) => t.owner_id))];

  const exportCSV = () =>
    downloadCSV(
      [
        ['Task', 'Owner', 'Status', 'Status age hours', 'Baseline due', 'Current due', 'Open downstream tasks', 'Latest confidence', 'Next action'],
        ...tasks.map((t) => [
          t.code, m.userName(t.owner_id), t.status, statusHours(t).toFixed(1), t.baseline_due, t.due_date, downstream(m, t.id), t.check_in?.confidence ?? '', t.check_in?.next ?? '',
        ]),
      ],
      'RHAI_Tracking.csv',
    );

  return (
    <>
      <Filters />
      <Actions>
        {m.manager && <Btn onClick={() => openDialog(<ThresholdsForm />)}>Tracking thresholds</Btn>}
        <Btn onClick={exportCSV}>Export tracking CSV</Btn>
      </Actions>
      <Note>Status age is measured from each status change. Cycle time is elapsed calendar time from first start to latest completion (including waits). WIP limits are warnings, not hard gates.</Note>
      <div className="portfolio-grid">
        {[
          ['Open tasks', open.length],
          ['Review SLA breaches', review.length],
          ['Stale updates', stale.length],
          ['Mean cycle time', cycle === null ? 'No eligible data' : `${cycle.toFixed(1)} days · ${done.length} tasks`],
        ].map(([k, v]) => (
          <div className="epanel" key={k}>
            <small>{k}</small>
            <h2>{v}</h2>
          </div>
        ))}
      </div>
      <h3>Workflow distribution</h3>
      {STATUSES.map((s) => {
        const n = tasks.filter((t) => t.status === s).length;
        return (
          <div style={{ margin: '10px 0' }} key={s}>
            {s} · {n}
            <div className="ebar">
              <i style={{ width: (tasks.length ? (n / tasks.length) * 100 : 0) + '%' }} />
            </div>
          </div>
        );
      })}
      <h3>Owner workload · active + review</h3>
      <Table
        headers={['Owner', 'WIP / limit', 'Blocked', 'Overdue', 'Signal']}
        rows={owners.map((id) => {
          const mine = tasks.filter((t) => t.owner_id === id);
          const wip = mine.filter((t) => t.status === 'In progress' || t.status === 'Review').length;
          return {
            key: id,
            cells: [
              m.userName(id),
              `${wip} / ${r.wip}`,
              mine.filter((t) => t.status === 'Blocked').length,
              mine.filter(m.overdue).length,
              wip > r.wip ? <span className="danger">Above WIP limit</span> : 'Within limit',
            ],
          };
        })}
      />
      <h3>Task tracking and downstream impact</h3>
      <Table
        headers={['Task', 'State / status age', 'Baseline variance', 'Latest update / next action', 'Exceptions', 'Downstream open', 'Actions']}
        rows={tasks.map((t) => ({
          key: t.id,
          cells: [
            `${t.code} · ${t.title}`,
            <>
              <Tag>{t.status}</Tag>
              <br />
              {statusHours(t).toFixed(1)} h
            </>,
            `${slip(t) > 0 ? '+' : ''}${slip(t)} calendar days`,
            t.check_in ? (
              <>
                {t.check_in.at.slice(0, 10)} · {t.check_in.confidence}
                <br />
                {t.check_in.next}
              </>
            ) : (
              'No check-in recorded'
            ),
            [m.overdue(t) && 'OVERDUE', review.includes(t) && 'REVIEW SLA', stale.includes(t) && 'STALE UPDATE', t.rework_hold && 'REWORK'].filter(Boolean).join(' · ') || '—',
            downstream(m, t.id),
            <>
              <Btn onClick={() => openDetail(t.id)}>View</Btn>
              {m.canEdit(t) && <Btn onClick={() => openDialog(<CheckInDialog id={t.id} />)}>Check-in</Btn>}
            </>,
          ],
        }))}
      />
    </>
  );
}

function CapacityForm() {
  const m = useModel();
  return (
    <Modal title="Weekly engineering capacity" onSubmit={(f) => teamApi.capacity(Object.fromEntries(m.activeUsers.map((u) => [u.id, num(f, u.id)])))}>
      <p>Available hours per engineer over the upcoming 7 calendar days.</p>
      <div className="egrid">
        {m.activeUsers.map((u) => (
          <Field key={u.id} label={u.name} name={u.id} type="number" max={168} defaultValue={u.capacity} required />
        ))}
      </div>
    </Modal>
  );
}

/** Remaining estimate spread evenly over the task's planned calendar days. */
const perDay = (t: Task) => Math.max(0, t.estimate - t.actual) / Math.max(1, daysBetween(t.start_date, t.due_date) + 1);

export function WorkloadView() {
  const m = useModel();
  const end = addDays(m.today, 6);
  return (
    <>
      <Actions>{m.manager && <Btn onClick={() => openDialog(<CapacityForm />)}>Set weekly capacity</Btn>}</Actions>
      <Note>
        Upcoming 7 days: {m.today} to {end}. Remaining estimated hours are distributed evenly across each task’s planned calendar days and counted where they overlap this window. This is
        a planning estimate; overdue backlog is shown separately.
      </Note>
      <Table
        headers={['Engineer', '7-day planned hours', 'Capacity', 'Utilization', 'Overdue backlog', 'Logged hours']}
        rows={m.activeUsers.map((u) => {
          const mine = m.tasks.filter((t) => t.owner_id === u.id);
          const hours = mine
            .filter((t) => t.status !== 'Done')
            .reduce((n, t) => {
              const from = t.start_date > m.today ? t.start_date : m.today;
              const to = t.due_date < end ? t.due_date : end;
              return n + perDay(t) * Math.max(0, daysBetween(from, to) + 1);
            }, 0);
          const pct = u.capacity ? (hours / u.capacity) * 100 : hours ? 100 : 0;
          return {
            key: u.id,
            cells: [
              u.name,
              hours.toFixed(1) + ' h',
              u.capacity + ' h',
              <>
                <div className="ebar">
                  <i style={{ width: Math.min(pct, 100) + '%', background: hours > u.capacity ? '#d85a65' : '#3c8aaf' }} />
                </div>
                {u.capacity ? Math.round(pct) + '%' : hours ? 'No capacity' : '—'}
              </>,
              mine.filter(m.overdue).length,
              mine.reduce((n, t) => n + t.actual, 0).toFixed(1) + ' h',
            ],
          };
        })}
      />
    </>
  );
}

export function CapacityView() {
  const m = useModel();
  const dates = Array.from({ length: 7 }, (_, n) => addDays(m.today, n));
  return (
    <>
      <Actions>{m.manager && <Btn onClick={() => openDialog(<CapacityForm />)}>Set capacity</Btn>}</Actions>
      <Note>Seven calendar days. Remaining estimated hours are distributed across each task’s planned calendar days. Daily comparison uses weekly capacity ÷ 7, rather than a shift/working-day calendar. Overdue backlog is shown separately.</Note>
      <Table
        headers={['Engineer', ...dates.map((d) => d.slice(5)), 'Overdue backlog']}
        rows={(m.manager ? m.activeUsers : m.activeUsers.filter((u) => u.id === m.me.id)).map((u) => {
          const mine = m.tasks.filter((t) => t.owner_id === u.id);
          const cap = u.capacity / 7;
          return {
            key: u.id,
            cells: [
              u.name,
              ...dates.map((d) => {
                const h = mine.filter((t) => t.status !== 'Done' && t.start_date <= d && t.due_date >= d).reduce((n, t) => n + perDay(t), 0);
                const [background, color] = h > cap ? ['#ffe2e7', '#b9334c'] : h > cap * 0.8 ? ['#fff1ce', '#9e6a13'] : ['#e5f5ed', '#207955'];
                return (
                  <div className="heatcell" style={{ background, color }}>
                    <b>{h.toFixed(1)}h</b>
                    <small>of {cap.toFixed(1)}h</small>
                  </div>
                );
              }),
              mine.filter(m.overdue).length,
            ],
          };
        })}
      />
    </>
  );
}
