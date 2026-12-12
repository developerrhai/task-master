import { Modal } from '@/components/dialog';
import { Field, MultiSelect, num, optional, Select, text, TextArea } from '@/components/fields';
import { PHASES, PRIORITIES, STATUSES, TYPES } from '@/config/navigation';
import { addDays, useModel } from '@/lib/model';
import { openDialog } from '@/lib/uiStore';
import { taskApi } from '@/services/task.service';
import { openDetail } from './TaskDetail';

export const openTaskForm = (id?: string) => openDialog(<TaskForm id={id} />);

function TaskForm({ id }: { id?: string }) {
  const m = useModel();
  const t = id ? m.task(id) : undefined;
  if (!id && !m.manager) return <Modal title="New task">Ask your manager to create and assign the task.</Modal>;
  if (!m.projects.length) return <Modal title="New task">Create a project first.</Modal>;

  const taskList = m.tasks.filter((x) => x.id !== id).map((x) => ({ id: x.id, name: `${x.code} · ${x.title}` }));

  async function save(f: FormData) {
    const body = {
      title: text(f, 'title'),
      parent_id: optional(f, 'parent_id'),
      project_id: text(f, 'project_id'),
      type: text(f, 'type'),
      item_id: optional(f, 'item_id'),
      owner_id: text(f, 'owner_id'),
      reviewer_id: optional(f, 'reviewer_id'),
      priority: text(f, 'priority'),
      status: text(f, 'status'),
      start_date: text(f, 'start_date'),
      due_date: text(f, 'due_date'),
      estimate: num(f, 'estimate'),
      progress_pct: Math.round(num(f, 'progress_pct')),
      rev: text(f, 'rev'),
      url: text(f, 'url'),
      approval: text(f, 'approval') === 'yes',
      stage: text(f, 'stage'),
      discipline: text(f, 'discipline'),
      tags: text(f, 'tags'),
      description: text(f, 'description'),
      acceptance: text(f, 'acceptance'),
      blocker: text(f, 'blocker'),
      checklist: text(f, 'checklist').split('\n').map((x) => x.trim()).filter(Boolean),
      deps: f.getAll('deps').map(String),
      version: t?.version ?? 0,
    };
    if (id) {
      await taskApi.update(id, body);
      openDetail(id);
    } else await taskApi.create(body);
  }

  return (
    <Modal title={t ? 'Edit task · ' + t.code : 'New engineering task'} onSubmit={save}>
      <div className="egrid">
        <Field label="Task / deliverable title" name="title" defaultValue={t?.title} required maxLength={200} />
        <Select label="Parent task / work package" name="parent_id" list={taskList} value={t?.parent_id ?? ''} empty="Top-level task" />
        <Select label="Project" name="project_id" list={m.projects} value={t?.project_id ?? m.projects[0]!.id} required />
        <Select label="Work type" name="type" list={TYPES} value={t?.type ?? 'Design'} empty={null} />
        <Select
          label="Linked part / assembly"
          name="item_id"
          list={m.items.map((i) => ({ id: i.id, name: `${i.code} · ${i.name}` }))}
          value={t?.item_id ?? ''}
          empty="No linked item (design only)"
        />
        <Select label="Assigned engineer" name="owner_id" list={m.activeUsers} value={t?.owner_id ?? m.me.id} required />
        <Select label="Reviewer" name="reviewer_id" list={m.activeUsers} value={t?.reviewer_id ?? ''} empty="Not assigned" />
        <Select label="Priority" name="priority" list={PRIORITIES} value={t?.priority ?? 'Medium'} empty={null} />
        <Select label="Status" name="status" list={STATUSES} value={t?.status ?? 'Backlog'} empty={null} />
        <Field label="Start date" name="start_date" type="date" defaultValue={t?.start_date ?? m.today} required />
        <Field label="Due date" name="due_date" type="date" defaultValue={t?.due_date ?? addDays(m.today, 7)} required />
        <Field label="Estimated hours" name="estimate" type="number" defaultValue={t?.estimate ?? 8} required />
        <Field label="Reported progress % (used without checklist)" name="progress_pct" type="number" max={99} defaultValue={t?.progress_pct ?? 0} />
        <Field label="Drawing / task revision" name="rev" defaultValue={t?.rev ?? 'A'} required />
        <Field label="Drawing / CAD document URL (https)" name="url" type="url" defaultValue={t?.url} />
        <Select
          label="Approval required"
          name="approval"
          list={[
            { id: 'yes', name: 'Yes — review before completion' },
            { id: 'no', name: 'No' },
          ]}
          value={(t?.approval ?? true) ? 'yes' : 'no'}
          empty={null}
        />
        <Select label="Engineering stage" name="stage" list={PHASES} value={t?.stage ?? 'Detailed design'} empty={null} />
        <Field label="Discipline / work package" name="discipline" defaultValue={t?.discipline} />
        <Field label="Labels / tags" name="tags" defaultValue={t?.tags} />
        <TextArea label="Deliverable description" name="description" value={t?.description} />
        <TextArea label="Acceptance criteria / verification method" name="acceptance" value={t?.acceptance} />
        <TextArea label="Blocker / delay reason" name="blocker" value={t?.blocker} />
        <TextArea label="Checklist (one item per line)" name="checklist" value={t?.checks.map((c) => c.text).join('\n')} />
        <MultiSelect label="Predecessor tasks (Ctrl / Cmd to select multiple)" name="deps" list={taskList} value={t?.deps ?? []} />
      </div>
    </Modal>
  );
}
