import { options } from '@/components/fields';
import { Btn, Table, Tag } from '@/components/ui';
import { STATUSES, TYPES } from '@/config/navigation';
import { useModel } from '@/lib/model';
import { NO_FILTER, ui, type Filter } from '@/lib/uiStore';
import type { Task } from '@/types';
import { openDetail } from './TaskDetail';

export function TaskTable({ tasks }: { tasks: Task[] }) {
  const m = useModel();
  return (
    <Table
      headers={['Task / deliverable', 'Project · Item', 'Owner', 'Status', 'Due', 'Hours', 'Action']}
      rows={tasks.map((t) => ({
        key: t.id,
        cells: [
          <>
            <b>
              {t.code} · {t.title}
            </b>
            <br />
            <Tag>{t.type}</Tag>
            <Tag>{t.priority}</Tag>
          </>,
          <>
            {m.projectName(t.project_id)}
            <br />
            <small>{m.itemName(t.item_id)}</small>
          </>,
          m.userName(t.owner_id),
          <>
            <Tag>{t.status}</Tag>
            {t.gate.length > 0 && t.status !== 'Done' && <small> Release checks pending</small>}
          </>,
          <span className={m.overdue(t) ? 'danger' : ''}>{t.due_date}</span>,
          `${t.actual.toFixed(1)} / ${t.estimate}`,
          <Btn onClick={() => openDetail(t.id)}>Open</Btn>,
        ],
      }))}
    />
  );
}

export const setFilter = (patch: Partial<Filter>) => ui.setState((s) => ({ filter: { ...s.filter, ...patch }, page: 0 }));

export function Filters() {
  const m = useModel();
  const filter = ui((s) => s.filter);
  const select = (key: keyof Filter, all: string, list: readonly (string | { id: string; name: string })[]) => (
    <select value={filter[key]} aria-label={all} onChange={(e) => setFilter({ [key]: e.target.value })}>
      <option value="">{all}</option>
      {options(list)}
    </select>
  );
  return (
    <div className="efilters">
      <input placeholder="Search task, part or owner" value={filter.q} onChange={(e) => setFilter({ q: e.target.value })} />
      {select('project', 'All projects', m.projects)}
      {select('owner', 'All owners', m.users)}
      {select('type', 'All types', TYPES)}
      {select('status', 'All statuses', STATUSES)}
      <Btn onClick={() => ui.setState({ filter: NO_FILTER, due: '', page: 0 })}>Clear filters</Btn>
    </div>
  );
}

/** Tasks after the shared filters. */
export function useFiltered(): Task[] {
  const m = useModel();
  const filter = ui((s) => s.filter);
  return m.tasks.filter(m.matches(filter));
}
