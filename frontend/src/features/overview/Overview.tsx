import { Actions, Bar, Btn, Metrics, Table } from '@/components/ui';
import { openItemForm } from '@/features/items/Items';
import { openProjectForm } from '@/features/projects/ProjectForms';
import { ProjectButtons } from '@/features/projects/Projects';
import { openTaskForm } from '@/features/tasks/TaskForm';
import { TaskTable } from '@/features/tasks/TaskTable';
import { useModel } from '@/lib/model';
import { act } from '@/lib/query';
import { planningApi } from '@/services/planning.service';
import type { Task } from '@/types';
import { Analytics } from './Analytics';

export function Overview() {
  const m = useModel();
  const count = (list: Task[], keep: (t: Task) => boolean) => list.filter(keep).length;

  if (!m.manager) {
    const mine = m.roleTasks;
    const done = count(mine, (t) => t.status === 'Done');
    const hint = 'Your assigned work and reviews';
    return (
      <>
        <Analytics />
        <Metrics
          items={[
            ['My open tasks', mine.length - done, hint],
            ['My overdue tasks', count(mine, m.overdue), hint],
            ['Awaiting review', count(mine, (t) => t.status === 'Review'), hint],
            ['My completed tasks', done, hint],
          ]}
        />
        <h3>My active work</h3>
        <TaskTable tasks={mine.filter((t) => t.status !== 'Done')} />
      </>
    );
  }

  const done = count(m.tasks, (t) => t.status === 'Done');
  const hint = 'Across your workspace';
  return (
    <>
      <Analytics />
      <Metrics
        items={[
          ['Open tasks', m.tasks.length - done, hint],
          ['Overdue', count(m.tasks, m.overdue), hint],
          ['Awaiting review', count(m.tasks, (t) => t.status === 'Review'), hint],
          ['Completed', done, hint],
        ]}
      />
      <Actions>
        <Btn onClick={() => openProjectForm()}>New project</Btn>
        <Btn onClick={() => openItemForm()}>Add part / assembly</Btn>
        <Btn className="primary" onClick={() => openTaskForm()}>
          New task
        </Btn>
        {!m.projects.length && !m.tasks.length && <Btn onClick={() => act(planningApi.loadDemo, 'Demo data loaded')}>Load 50 demo tasks</Btn>}
      </Actions>
      <h3>Project delivery</h3>
      <Table
        headers={['Project', 'Owner', 'Target', 'Task completion', 'Progress', 'Action']}
        rows={m.projects.map((p) => {
          const s = m.summary(p);
          return {
            key: p.id,
            cells: [
              p.name,
              m.userName(p.owner_id),
              p.due_date,
              `${s.done} / ${s.tasks.length}`,
              <>
                <Bar pct={s.percent} />
                {s.percent}%
              </>,
              <ProjectButtons project={p} />,
            ],
          };
        })}
      />
      <h3>Tasks needing attention</h3>
      <TaskTable tasks={m.tasks.filter((t) => m.overdue(t) || t.status === 'Blocked' || t.status === 'Review')} />
    </>
  );
}
