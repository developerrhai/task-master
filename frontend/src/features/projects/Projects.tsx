import { Actions, Btn, Note, Table } from '@/components/ui';
import { paragraph, printReport, tableHTML } from '@/lib/export';
import { money, useModel } from '@/lib/model';
import { act } from '@/lib/query';
import { ui } from '@/lib/uiStore';
import { planningApi } from '@/services/planning.service';
import type { Project } from '@/types';
import { openDossier, openProjectForm } from './ProjectForms';

function openChat(projectId: string) {
  ui.setState({ chatProject: projectId });
  ui.getState().go('Chats');
}

export function ProjectButtons({ project: p, removable }: { project: Project; removable?: boolean }) {
  const m = useModel();
  return (
    <>
      <Btn onClick={() => openDossier(p.id)}>Summary</Btn>
      <Btn onClick={() => openChat(p.id)}>Chat</Btn>
      {m.manager && <Btn onClick={() => openProjectForm(p.id)}>Edit</Btn>}
      {m.manager && removable && (
        <Btn onClick={() => confirm(`Delete ${p.name}? This cannot be undone.`) && act(() => planningApi.deleteProject(p.id), 'Project deleted')}>Delete</Btn>
      )}
    </>
  );
}

export function ProjectsView() {
  const m = useModel();
  return (
    <>
      <Actions>
        {m.manager && (
          <Btn className="primary" onClick={() => openProjectForm()}>
            New project
          </Btn>
        )}
      </Actions>
      <Table
        headers={['Project / reference', 'Owner', 'Start → target', 'Description', 'Action']}
        rows={m.projects.map((p) => ({
          key: p.id,
          cells: [
            <>
              <b>{p.name}</b>
              <br />
              {p.code}
            </>,
            m.userName(p.owner_id),
            `${p.start_date} → ${p.due_date}`,
            p.description,
            <ProjectButtons project={p} removable />,
          ],
        }))}
      />
    </>
  );
}

export function PortfolioView() {
  const m = useModel();
  const list = m.manager ? m.projects : m.projects.filter((p) => m.tasks.some((t) => t.project_id === p.id && t.owner_id === m.me.id));
  const print = () =>
    printReport(
      paragraph('RHAI Task Manager · Portfolio Status', 'h1') +
        paragraph(`${m.today} · ${m.me.company_code}`) +
        tableHTML(
          ['Project', 'Manager', 'Target', 'Health', 'Done / total', 'Overdue', 'Actual labor / budget'],
          list.map((p) => {
            const h = m.health(p);
            return [p.name, m.userName(p.owner_id), p.due_date, h.label, `${h.done} / ${h.tasks.length}`, h.late, `${money(h.cost)} / ${money(p.budget)}`];
          }),
        ),
    );
  return (
    <>
      <Actions>
        <Btn onClick={print}>Print portfolio / PDF</Btn>
        {m.manager && (
          <Btn className="primary" onClick={() => openProjectForm()}>
            New project
          </Btn>
        )}
      </Actions>
      <div className="portfolio-grid">
        {list.length ? (
          list.map((p) => {
            const h = m.health(p);
            return (
              <div className="epanel project-card" key={p.id} style={{ borderTop: `3px solid ${h.color}` }}>
                <div className="card-top">
                  <span className="etag" style={{ color: h.color }}>
                    {h.label}
                  </span>
                  <span className="muted">{p.code}</span>
                </div>
                <h3>{p.name}</h3>
                <p className="muted">
                  {p.customer || 'Internal project'} · {m.userName(p.owner_id)}
                </p>
                <div className="ebar">
                  <i style={{ width: h.percent + '%', background: h.color }} />
                </div>
                <div className="card-top">
                  <b>{h.percent}% complete</b>
                  <small>
                    {h.done}/{h.tasks.length} tasks
                  </small>
                </div>
                <div className="project-facts">
                  <div>
                    <small>Open overdue</small>
                    <b>{h.late}</b>
                  </div>
                  <div>
                    <small>Blocked</small>
                    <b>{h.blocked}</b>
                  </div>
                  <div>
                    <small>Target</small>
                    <b>{p.due_date}</b>
                  </div>
                </div>
                <p className="muted">
                  Labor {money(h.cost)} / {money(p.budget)} budget
                </p>
                <Btn onClick={() => openDossier(p.id)}>Project summary</Btn>
              </div>
            );
          })
        ) : (
          <div className="empty">Add projects to see delivery health.</div>
        )}
      </div>
      <Note>Health is rule-based: Complete when all tasks are Done; Delayed if open tasks are overdue; At risk if tasks are blocked; otherwise On track. Budget compares logged labor at the project rate with its labor budget.</Note>
    </>
  );
}
