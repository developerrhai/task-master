import { PALETTE, STATUSES } from '@/config/navigation';
import { addDays, useModel } from '@/lib/model';

export function Analytics() {
  const m = useModel();
  const tasks = m.roleTasks;
  const counts = STATUSES.map((s) => tasks.filter((t) => t.status === s).length);
  const total = tasks.length;
  let at = 0;
  const stops = STATUSES.map((s, n) => {
    const next = at + (total ? (counts[n]! / total) * 100 : 0);
    const stop = `${PALETTE[s]} ${at}% ${next}%`;
    at = next;
    return stop;
  });
  const recent = Array.from({ length: 7 }, (_, n) => addDays(m.today, n - 6));
  const completed = recent.map((d) => tasks.filter((t) => t.status === 'Done' && t.completed_at?.slice(0, 10) === d).length);
  const max = Math.max(1, ...completed);
  const title = m.me.role === 'admin' ? 'Admin overview' : m.manager ? 'Manager overview' : 'Employee overview';
  const people = m.manager ? m.users.filter((u) => u.status === 'Active' || tasks.some((t) => t.owner_id === u.id)) : m.users.filter((u) => u.id === m.me.id);

  return (
    <>
      <div className="role-banner">
        <b>{title}</b>
        <span>
          {m.manager ? 'All project delivery and team workload' : 'Your assigned work and reviews'} · {total} tasks
        </span>
      </div>
      <div className="tmcharts">
        <div className="epanel">
          <h3>Task status distribution</h3>
          <div className="chart-inner">
            <div className="donut" role="img" aria-label="Task status distribution" style={{ background: `conic-gradient(${total ? stops.join(',') : '#e2e8f0 0% 100%'})` }}>
              <span>
                <b>{total}</b>
                <small>tasks</small>
              </span>
            </div>
            <div>
              {STATUSES.map((s, n) => (
                <div className="legend" key={s}>
                  <i style={{ background: PALETTE[s] }} />
                  {s}
                  <b>{counts[n]}</b>
                </div>
              ))}
            </div>
          </div>
        </div>
        <div className="epanel">
          <h3>Completions · last 7 days</h3>
          <div className="barplot">
            {recent.map((d, n) => (
              <div key={d}>
                <b>{completed[n]}</b>
                <i style={{ height: Math.max(4, (completed[n]! / max) * 90) }} />
                <small>{d.slice(5)}</small>
              </div>
            ))}
          </div>
          <p className="muted">Based on recorded completion dates.</p>
        </div>
        <div className="epanel">
          <h3>Plan vs actual hours</h3>
          {people.map((u) => {
            const mine = tasks.filter((t) => t.owner_id === u.id);
            const planned = mine.reduce((n, t) => n + t.estimate, 0);
            const logged = mine.reduce((n, t) => n + t.actual, 0);
            const top = Math.max(1, planned, logged);
            return (
              <div key={u.id}>
                <p className="muted">{u.name}</p>
                <div className="dualbar">
                  <i style={{ width: (planned / top) * 100 + '%', background: '#80a9ce' }} />
                  <span>{planned}h planned</span>
                </div>
                <div className="dualbar">
                  <i style={{ width: (logged / top) * 100 + '%', background: '#26a27e' }} />
                  <span>{logged.toFixed(1)}h actual</span>
                </div>
              </div>
            );
          })}
        </div>
      </div>
    </>
  );
}
