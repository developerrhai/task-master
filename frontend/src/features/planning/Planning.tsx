// Reusable templates and recurring schedules.
import { Modal } from '@/components/dialog';
import { Field, num, optional, Select, text, TextArea } from '@/components/fields';
import { Actions, Btn, Note, Table, Tag } from '@/components/ui';
import { FromTemplateDialog } from '@/features/tasks/TaskDialogs';
import { daysBetween, useModel } from '@/lib/model';
import { act } from '@/lib/query';
import { openDialog } from '@/lib/uiStore';
import { planningApi } from '@/services/planning.service';

export function TemplateForm({ sourceId }: { sourceId?: string }) {
  const m = useModel();
  const src = sourceId ? m.task(sourceId) : undefined;
  return (
    <Modal
      title="Reusable task template"
      onSubmit={(f) =>
        planningApi.addTemplate({
          name: text(f, 'name'), type: text(f, 'type'), estimate: num(f, 'estimate'), duration: Math.round(num(f, 'duration')),
          approval: text(f, 'approval') === 'Required', description: text(f, 'description'), acceptance: text(f, 'acceptance'),
          checks: text(f, 'checks').split('\n').map((x) => x.trim()).filter(Boolean),
        })
      }
    >
      <div className="egrid">
        <Field label="Template name" name="name" defaultValue={src?.title} required />
        <Select label="Work type" name="type" list={['General', 'Design']} value={src?.type === 'Design' ? 'Design' : 'General'} empty={null} />
        <Field label="Estimated hours" name="estimate" type="number" defaultValue={src?.estimate ?? 4} required />
        <Field
          label="Planned duration (calendar days)"
          name="duration"
          type="number"
          step={1}
          defaultValue={src ? Math.max(1, daysBetween(src.start_date, src.due_date) + 1) : 3}
          required
        />
        <Select label="Approval" name="approval" list={['Required', 'Not required']} value={src?.approval === false ? 'Not required' : 'Required'} empty={null} />
        <TextArea label="Description" name="description" value={src?.description} />
        <TextArea label="Acceptance criteria" name="acceptance" value={src?.acceptance} />
        <TextArea label="Checklist (one per line)" name="checks" value={src?.checks.map((c) => c.text).join('\n')} />
      </div>
    </Modal>
  );
}

export function TemplatesView() {
  const m = useModel();
  return (
    <>
      <Actions>
        {m.manager && (
          <>
            <Btn className="primary" onClick={() => openDialog(<TemplateForm />)}>
              Create template
            </Btn>
            <Btn onClick={() => openDialog(<FromTemplateDialog />)}>Create task from template</Btn>
          </>
        )}
      </Actions>
      <div className="template-grid">
        {m.templates.length ? (
          m.templates.map((t) => (
            <div className="epanel" key={t.id}>
              <Tag>{t.type}</Tag>
              <h3>{t.name}</h3>
              <p className="muted">
                {t.duration} calendar days · {t.estimate}h planned · {t.approval ? 'Approval required' : 'No approval'}
              </p>
              <p>{t.description}</p>
              <p className="muted">{t.checks.length} checklist items</p>
              {m.manager && <Btn onClick={() => openDialog(<FromTemplateDialog templateId={t.id} />)}>Create task</Btn>}
            </div>
          ))
        ) : (
          <div className="empty">Create a template or save one from a task detail screen.</div>
        )}
      </div>
    </>
  );
}

function RecurringForm() {
  const m = useModel();
  if (!m.templates.length) return <Modal title="Recurring task schedule">Create a reusable template first.</Modal>;
  return (
    <Modal
      title="Recurring task schedule"
      onSubmit={(f) =>
        planningApi.addRecurring({
          name: text(f, 'name'), template_id: text(f, 'template_id'), project_id: text(f, 'project_id'), owner_id: text(f, 'owner_id'),
          reviewer_id: optional(f, 'reviewer_id'), next_date: text(f, 'next_date'), interval_days: Math.round(num(f, 'interval_days')),
          allow_overlap: text(f, 'overlap') === 'Allow overlap',
        })
      }
    >
      <div className="egrid">
        <Field label="Schedule name" name="name" required />
        <Select label="Template" name="template_id" list={m.templates} required />
        <Select label="Project" name="project_id" list={m.projects.filter((p) => p.phase !== 'Closed')} required />
        <Select label="Owner" name="owner_id" list={m.activeUsers} required />
        <Select label="Independent reviewer" name="reviewer_id" list={m.activeUsers} />
        <Field label="First occurrence date" name="next_date" type="date" defaultValue={m.today} required />
        <Field label="Repeat every calendar days" name="interval_days" type="number" step={1} defaultValue={7} required />
        <Select label="If previous occurrence remains open" name="overlap" list={['Wait for completion', 'Allow overlap']} value="Wait for completion" empty={null} />
      </div>
      <Note>The server creates tasks on schedule, even when nobody is signed in. At most one occurrence is created per schedule per day; missed dates roll forward rather than creating duplicates.</Note>
    </Modal>
  );
}

export function RecurringView() {
  const m = useModel();
  return (
    <>
      <Actions>
        {m.manager && (
          <Btn className="primary" onClick={() => openDialog(<RecurringForm />)}>
            New schedule
          </Btn>
        )}
        <Btn onClick={() => act(planningApi.runCheck, 'Scheduled check completed')}>Run scheduled check</Btn>
      </Actions>
      <Note>Tasks are generated automatically by the server on their scheduled dates.</Note>
      <Table
        headers={['Schedule / template', 'Owner / project', 'Next occurrence', 'Repeat / overlap', 'Last task', 'State', 'Action']}
        rows={m.recurring.map((r) => ({
          key: r.id,
          cells: [
            <>
              <b>{r.name}</b>
              <br />
              {m.templates.find((t) => t.id === r.template_id)?.name ?? 'Missing template'}
            </>,
            <>
              {m.userName(r.owner_id)}
              <br />
              {m.projectName(r.project_id)}
            </>,
            r.next_date,
            <>
              {r.interval_days} days
              <br />
              {r.allow_overlap ? 'Overlap allowed' : 'Wait for completion'}
            </>,
            r.last_task_id ? (m.task(r.last_task_id)?.code ?? 'Deleted') : 'Not generated',
            <>
              {r.active ? 'Active' : 'Paused'}
              {r.error && (
                <>
                  <br />
                  <small className="danger">{r.error}</small>
                </>
              )}
            </>,
            m.manager && <Btn onClick={() => act(() => planningApi.toggleRecurring(r.id))}>{r.active ? 'Pause' : 'Resume'}</Btn>,
          ],
        }))}
      />
    </>
  );
}
