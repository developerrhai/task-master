import { Modal } from '@/components/dialog';
import { Field, num, optional, Select, text, TextArea } from '@/components/fields';
import { Actions, Btn, Facts, Note } from '@/components/ui';
import { PHASES } from '@/config/navigation';
import { TaskTable } from '@/features/tasks/TaskTable';
import { paragraph, printReport, tableHTML } from '@/lib/export';
import { addDays, money, useModel } from '@/lib/model';
import { openDialog } from '@/lib/uiStore';
import { planningApi } from '@/services/planning.service';

export const openProjectForm = (id?: string) => openDialog(<ProjectForm id={id} />);
export const openDossier = (id: string) => openDialog(<Dossier id={id} />);

function ProjectForm({ id }: { id?: string }) {
  const m = useModel();
  const p = id ? m.project(id) : undefined;
  return (
    <Modal
      title={p ? 'Edit engineering project' : 'New engineering project'}
      onSubmit={(f) =>
        planningApi.saveProject(id, {
          name: text(f, 'name'), code: text(f, 'code'), owner_id: text(f, 'owner_id'), start_date: text(f, 'start_date'), due_date: text(f, 'due_date'),
          customer: text(f, 'customer'), phase: text(f, 'phase'), budget: num(f, 'budget'), rate: num(f, 'rate'),
          description: text(f, 'description'), acceptance: text(f, 'acceptance'), version: p?.version ?? 0,
        })
      }
    >
      <div className="egrid">
        <Field label="Project name" name="name" defaultValue={p?.name} required />
        <Field label="Project code" name="code" defaultValue={p?.code} required />
        <Select label="Project owner" name="owner_id" list={m.activeUsers} value={p?.owner_id ?? m.me.id} required />
        <Field label="Start date" name="start_date" type="date" defaultValue={p?.start_date ?? m.today} required />
        <Field label="Target date" name="due_date" type="date" defaultValue={p?.due_date ?? addDays(m.today, 30)} required />
        <Field label="Customer / business unit" name="customer" defaultValue={p?.customer} />
        <Select label="Project phase" name="phase" list={PHASES} value={p?.phase ?? 'Requirements'} empty={null} />
        <Field label="Labor budget (INR)" name="budget" type="number" defaultValue={p?.budget ?? 0} />
        <Field label="Standard labor rate (INR / hour)" name="rate" type="number" defaultValue={p?.rate ?? 0} />
        <TextArea label="Scope / customer requirements" name="description" value={p?.description} />
        <TextArea label="Project acceptance criteria" name="acceptance" value={p?.acceptance} />
      </div>
    </Modal>
  );
}

function Dossier({ id }: { id: string }) {
  const m = useModel();
  const p = m.project(id);
  if (!p) return <Modal title="Project">This project no longer exists.</Modal>;
  const s = m.summary(p);
  const facts: [string, string][] = [
    ['Customer', p.customer || 'Not specified'],
    ['Project manager', m.userName(p.owner_id)],
    ['Phase', p.phase],
    ['Planned dates', `${p.start_date} → ${p.due_date}`],
    ['Task completion', `${s.done} / ${s.tasks.length} (${s.percent}%)`],
    ['Hours: estimated / actual', `${s.estimated.toFixed(1)} / ${s.logged.toFixed(1)}`],
    ['Labor budget', money(p.budget)],
    ['Logged labor cost', money(s.cost)],
  ];
  const print = () =>
    printReport(
      paragraph('RHAI · Engineering Project Status', 'h1') +
        paragraph(`${p.code} · ${p.name} · ${m.today}`) +
        facts.map(([k, v]) => paragraph(`${k}: ${v}`)).join('') +
        paragraph('Scope', 'h2') +
        paragraph(p.description) +
        paragraph('Task register', 'h2') +
        tableHTML(['Task', 'Owner', 'Status', 'Due'], s.tasks.map((t) => [`${t.code} · ${t.title}`, m.userName(t.owner_id), t.status, t.due_date])) +
        paragraph('Open risks', 'h2') +
        tableHTML(
          ['Risk', 'Owner', 'Target', 'Mitigation'],
          m.risks.filter((r) => r.project_id === id && r.status !== 'Closed').map((r) => [r.title, m.userName(r.owner_id), r.due_date, r.mitigation]),
        ),
    );
  return (
    <Modal title={p.code + ' · Project delivery summary'}>
      <Actions>
        <Btn onClick={print}>Print project report</Btn>
        {m.manager && <Btn onClick={() => openDialog(<WorkflowForm projectId={id} />)}>Generate workflow tasks</Btn>}
      </Actions>
      <Facts items={facts} />
      <h3>Scope &amp; acceptance</h3>
      <p>{p.description}</p>
      <p>{p.acceptance || 'Not recorded'}</p>
      <h3>Project tasks</h3>
      <TaskTable tasks={s.tasks} />
      <Note>Labor cost = logged hours × project hourly rate. Material and procurement costs are excluded.</Note>
    </Modal>
  );
}

function WorkflowForm({ projectId }: { projectId: string }) {
  const m = useModel();
  return (
    <Modal
      title="Generate standard workflow"
      onSubmit={(f) =>
        planningApi.workflow(projectId, {
          owner_id: text(f, 'owner_id'), reviewer_id: text(f, 'reviewer_id'), start_date: text(f, 'start_date'),
          workflow: text(f, 'workflow'), item_id: optional(f, 'item_id'),
        })
      }
    >
      <p>Generate a linked design → validation → release workflow for {m.projectName(projectId)}.</p>
      <div className="egrid">
        <Select label="Task owner" name="owner_id" list={m.activeUsers} value={m.me.id} required />
        <Select label="Independent reviewer" name="reviewer_id" list={m.activeUsers} required />
        <Field label="Workflow start" name="start_date" type="date" defaultValue={m.today} required />
        <Select label="Workflow" name="workflow" list={['Design development', 'Part qualification', 'Assembly verification']} value="Design development" empty={null} />
        <Select
          label="Linked item (required for part / assembly)"
          name="item_id"
          list={m.items.filter((i) => i.project_id === projectId).map((i) => ({ id: i.id, name: `${i.code} · ${i.name}` }))}
        />
      </div>
    </Modal>
  );
}
