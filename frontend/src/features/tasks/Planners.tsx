// Board, calendar and timeline.
import { Bar, Btn, Note, Tag } from '@/components/ui';
import { PALETTE, STATUSES } from '@/config/navigation';
import { DAY, useModel } from '@/lib/model';
import { ui } from '@/lib/uiStore';
import { openDetail } from './TaskDetail';
import { Filters, useFiltered } from './TaskTable';

export function Board() {
  const m = useModel();
  const tasks = useFiltered();
  return (
    <>
      <Filters />
      <div className="eboard">
        {STATUSES.map((status) => {
          const lane = tasks.filter((t) => t.status === status);
          return (
            <div className="elane" key={status}>
              <b>
                {status} <span className="etag">{lane.length}</span>
              </b>
              {lane.map((t) => (
                <div
                  className="ecard"
                  role="button"
                  tabIndex={0}
                  key={t.id}
                  style={{ borderTop: `3px solid ${m.overdue(t) ? '#df5362' : PALETTE[t.status]}` }}
                  onClick={() => openDetail(t.id)}
                  onKeyDown={(e) => (e.key === 'Enter' || e.key === ' ') && openDetail(t.id)}
                >
                  <small>
                    {t.code} · {t.type}
                  </small>
                  <h3>{t.title}</h3>
                  <Tag>{t.priority}</Tag>
                  <Tag>{'Rev ' + t.rev}</Tag>
                  <p className="muted">{m.itemName(t.item_id)}</p>
                  <Bar pct={t.progress} />
                  <small>
                    {m.userName(t.owner_id)}
                    <br />
                    <span className={m.overdue(t) ? 'danger' : ''}>Due {t.due_date}</span>
                  </small>
                </div>
              ))}
            </div>
          );
        })}
      </div>
    </>
  );
}

const iso = (d: Date) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;

export function Calendar() {
  const m = useModel();
  const tasks = useFiltered();
  const month = ui((s) => s.month);
  const [year, mon] = month.split('-').map(Number) as [number, number];
  const start = new Date(year, mon - 1, 1);
  start.setDate(1 - ((start.getDay() + 6) % 7));
  const step = (n: number) => {
    const d = new Date(year, mon - 1 + n, 15);
    ui.setState({ month: iso(d).slice(0, 7) });
  };
  return (
    <>
      <div className="eactions">
        <Btn onClick={() => step(-1)}>← Previous</Btn>
        <input type="month" value={month} aria-label="Calendar month" onChange={(e) => e.target.value && ui.setState({ month: e.target.value })} />
        <Btn onClick={() => step(1)}>Next →</Btn>
      </div>
      <Filters />
      <div style={{ overflow: 'auto' }}>
        <div className="calendar">
          {['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'].map((d) => (
            <div className="cal-head" key={d}>
              {d}
            </div>
          ))}
          {Array.from({ length: 42 }, (_, n) => {
            const d = new Date(start);
            d.setDate(start.getDate() + n);
            const day = iso(d);
            return (
              <div key={day} className={`cal-day${d.getMonth() !== mon - 1 ? ' other' : ''}${day === m.today ? ' today' : ''}`}>
                <b>{d.getDate()}</b>
                {tasks
                  .filter((t) => t.due_date === day)
                  .map((t) => (
                    <Btn key={t.id} className="cal-task" onClick={() => openDetail(t.id)}>
                      {t.code} · {t.title}
                    </Btn>
                  ))}
              </div>
            );
          })}
        </div>
      </div>
    </>
  );
}

export function Timeline() {
  const tasks = useFiltered();
  const dates = tasks.flatMap((t) => [Date.parse(t.start_date), Date.parse(t.due_date)]);
  const min = dates.length ? Math.min(...dates) : Date.now();
  const max = dates.length ? Math.max(...dates) : min;
  const range = Math.max(DAY, max - min + DAY);
  return (
    <>
      <Filters />
      <Note>
        Planned schedule · {new Date(min).toISOString().slice(0, 10)} to {new Date(max).toISOString().slice(0, 10)}. Dependencies are enforced when starting or completing tasks.
      </Note>
      <div className="etable">
        <div className="etimeline">
          {tasks.length ? (
            tasks.map((t) => (
              <div className="etrow" key={t.id}>
                <div>
                  <Btn onClick={() => openDetail(t.id)}>{t.code}</Btn> {t.title}
                  <br />
                  <small>
                    {t.start_date} → {t.due_date}
                  </small>
                </div>
                <div className="etrack">
                  <i
                    title={t.title}
                    style={{
                      left: `${((Date.parse(t.start_date) - min) / range) * 100}%`,
                      width: `${((Date.parse(t.due_date) - Date.parse(t.start_date) + DAY) / range) * 100}%`,
                      background: t.status === 'Done' ? '#28a081' : '#4383db',
                    }}
                  />
                </div>
              </div>
            ))
          ) : (
            <p className="empty">Create tasks to see the schedule.</p>
          )}
        </div>
      </div>
    </>
  );
}
