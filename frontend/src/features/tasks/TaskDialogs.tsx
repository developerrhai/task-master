// Small dialogs opened from a task.
import { useQuery } from '@tanstack/react-query';
import { Modal } from '@/components/dialog';
import { Field, num, optional, Select, text, TextArea } from '@/components/fields';
import { Actions, Btn, Note, Table } from '@/components/ui';
import { download, paragraph, printReport } from '@/lib/export';
import { useModel, type Model } from '@/lib/model';
import { act, reload } from '@/lib/query';
import { openDialog } from '@/lib/uiStore';
import { taskApi } from '@/services/task.service';
import { workspaceApi } from '@/services/work.service';
import type { Task } from '@/types';
import { exportTasksCSV } from './csv';
import { openDetail } from './TaskDetail';

type Props = { id: string };

export function CommentDialog({ id }: Props) {
  const m = useModel();
  return (
    <Modal
      title={'Add comment · ' + m.task(id)?.code}
      onSubmit={async (f) => {
        await taskApi.comment(id, text(f, 'text'));
        openDetail(id);
      }}
    >
      <div className="egrid">
        <TextArea label="Comment" name="text" required />
      </div>
    </Modal>
  );
}

export function LogDialog({ id }: Props) {
  const m = useModel();
  return (
    <Modal
      title={'Log time · ' + m.task(id)?.code}
      onSubmit={async (f) => {
        await taskApi.log(id, { date: text(f, 'date'), hours: num(f, 'hours'), note: text(f, 'note') });
        openDetail(id);
      }}
    >
      <div className="egrid">
        <Field label="Work date" name="date" type="date" defaultValue={m.today} max={m.today} required />
        <Field label="Hours (maximum 24)" name="hours" type="number" max={24} defaultValue={1} required />
        <TextArea label="Work performed" name="note" />
      </div>
    </Modal>
  );
}

export function StopTimerDialog({ id }: Props) {
  const m = useModel();
  const timer = m.timerOn(id);
  if (!timer) return <Modal title="Timer">No timer is running on this task.</Modal>;
  const hours = Math.max(0.01, Math.round(((Date.now() - Date.parse(timer.started_at)) / 3_600_000) * 100) / 100);
  return (
    <Modal
      title="Review timer entry"
      onSubmit={async (f) => {
        await taskApi.stopTimer(id, { date: text(f, 'date'), hours: num(f, 'hours'), note: text(f, 'note') });
        openDetail(id);
      }}
    >
      <p>Started {new Date(timer.started_at).toLocaleString('en-IN')}. Confirm the actual work duration before saving.</p>
      <div className="egrid">
        <Field label="Work date" name="date" type="date" defaultValue={m.today} max={m.today} required />
        <Field label="Hours" name="hours" type="number" defaultValue={Math.min(24, hours)} required />
        <TextArea label="Work performed" name="note" />
      </div>
    </Modal>
  );
}

export function RevertDialog({ id }: Props) {
  const m = useModel();
  return (
    <Modal title={'Revert Back · ' + m.task(id)?.code} onSubmit={(f) => taskApi.transition(id, 'revert', { target: text(f, 'target'), reason: text(f, 'reason') })}>
      <p>Approval is cleared. Existing hours, files and history are retained. Automatic review is paused until Move Forward is used.</p>
      <div className="egrid">
        <Select label="Return to" name="target" list={['In progress', 'Backlog']} value="In progress" empty={null} />
        <TextArea label="Required reason / corrections" name="reason" required />
      </div>
    </Modal>
  );
}

export function CheckInDialog({ id }: Props) {
  const m = useModel();
  return (
    <Modal
      title={'Progress check-in · ' + m.task(id)?.code}
      onSubmit={(f) => taskApi.checkIn(id, { confidence: text(f, 'confidence'), done: text(f, 'done'), next: text(f, 'next'), blocker: text(f, 'blocker') })}
    >
      <div className="egrid">
        <Select label="Delivery confidence" name="confidence" list={['On track', 'At risk', 'Off track']} value="On track" empty={null} />
        <TextArea label="Work completed since last update" name="done" />
        <TextArea label="Next action (required)" name="next" required />
        <TextArea label="Blocker / support needed" name="blocker" />
      </div>
    </Modal>
  );
}

export function DuplicateDialog({ id }: Props) {
  return <FromTemplateDialog duplicateId={id} />;
}

export function FromTemplateDialog({ templateId, duplicateId }: { templateId?: string; duplicateId?: string }) {
  const m = useModel();
  const open = m.projects.filter((p) => p.phase !== 'Closed');
  const source = duplicateId ? m.task(duplicateId) : undefined;
  if (!open.length) return <Modal title="New task">Create an open project first.</Modal>;
  if (!source && !m.templates.length) return <Modal title="New task">Create a reusable template first.</Modal>;
  return (
    <Modal
      title={source ? 'Duplicate task as new work' : 'Create task from template'}
      onSubmit={(f) =>
        taskApi.fromTemplate({
          template_id: source ? null : text(f, 'template_id'),
          duplicate_id: source?.id ?? null,
          title: text(f, 'title'),
          project_id: text(f, 'project_id'),
          owner_id: text(f, 'owner_id'),
          reviewer_id: optional(f, 'reviewer_id'),
          start_date: text(f, 'start_date'),
        })
      }
    >
      <div className="egrid">
        {!source && <Select label="Template" name="template_id" list={m.templates} value={templateId || m.templates[0]!.id} required />}
        <Field label="Task title (leave blank to use template name)" name="title" defaultValue={source ? source.title + ' — copy' : ''} />
        <Select label="Project" name="project_id" list={open} value={source?.project_id ?? open[0]!.id} required />
        <Select label="Task owner" name="owner_id" list={m.activeUsers} value={source?.owner_id ?? m.me.id} required />
        <Select label="Independent reviewer" name="reviewer_id" list={m.activeUsers} value={source?.reviewer_id ?? ''} empty="Select reviewer" />
        <Field label="Start date" name="start_date" type="date" defaultValue={m.today} required />
      </div>
      <Note>New task starts in Backlog. Dependencies, approvals, time logs, comments, attachments, parent links and completion history are cleared.</Note>
    </Modal>
  );
}

export function FilesDialog({ id }: Props) {
  const m = useModel();
  const t = m.task(id)!;
  const detail = useQuery({ queryKey: ['task', id], queryFn: () => workspaceApi.task(id) });
  const files = detail.data?.files ?? [];
  const canUpload = m.canEdit(t) || t.reviewer_id === m.me.id;
  return (
    <Modal title={'Files & sharing · ' + t.code}>
      <Note>Files are stored in your company workspace. The recipient can download and acknowledge them.</Note>
      <Actions>
        {canUpload && (
          <Btn className="primary" onClick={() => openDialog(<UploadDialog id={id} />)}>
            Upload &amp; share file
          </Btn>
        )}
      </Actions>
      <Table
        empty={detail.isLoading ? 'Loading…' : 'No files shared yet.'}
        headers={['File / note', 'From → To', 'Receipt', 'Actions']}
        rows={files.map((f) => ({
          key: f.id,
          cells: [
            <>
              {f.name}
              <br />
              <small>
                {f.note} · {Math.ceil(f.size / 1024)} KB
              </small>
            </>,
            `${m.userName(f.from_id)} → ${m.userName(f.to_id)}`,
            f.received_at ? 'Acknowledged ' + new Date(f.received_at).toLocaleString('en-IN') : 'Awaiting acknowledgement',
            <>
              <Btn onClick={() => act(async () => download(await taskApi.file(f.id), f.name, 'application/octet-stream'))}>Download</Btn>
              {f.to_id === m.me.id && !f.received_at && <Btn onClick={() => act(() => taskApi.acknowledge(f.id), 'Receipt acknowledged')}>Acknowledge receipt</Btn>}
            </>,
          ],
        }))}
      />
      <p>Limit: 10 MB per file.</p>
    </Modal>
  );
}

function UploadDialog({ id }: Props) {
  const m = useModel();
  const t = m.task(id)!;
  return (
    <Modal
      title={'Upload & share · ' + t.code}
      onSubmit={async (f) => {
        const file = f.get('file') as File;
        if (!file.size || file.size > 10 * 1024 * 1024) throw new Error('Select a non-empty file of at most 10 MB.');
        await taskApi.upload(id, f);
        await reload();
        openDialog(<FilesDialog id={id} />);
      }}
    >
      <div className="egrid">
        <label>
          Select file
          <input name="file" type="file" required />
        </label>
        <Select label="Share with" name="to_id" list={m.activeUsers} value={t.reviewer_id ?? t.owner_id} required empty={null} />
        <TextArea label="Message / revision note" name="note" />
      </div>
    </Modal>
  );
}

export function EmailDialog({ id }: Props) {
  const m = useModel();
  const t = m.task(id)!;
  const body = `Task: ${t.title}\nOwner: ${m.userName(t.owner_id)}\nStatus: ${t.status}\nDue: ${t.due_date}\n${t.description}`;
  return (
    <Modal title="Prepare task email">
      <p>Opens your email application. Add any exported files manually.</p>
      <a className="primary" href={`mailto:?subject=${encodeURIComponent(t.code + ' · ' + t.title)}&body=${encodeURIComponent(body)}`}>
        Open email draft
      </a>
    </Modal>
  );
}

function taskReport(m: Model, t: Task): string {
  return [
    paragraph(`${t.code} · ${t.title}`, 'h1'),
    paragraph(m.projectName(t.project_id)),
    paragraph(`Status: ${t.status} · Revision ${t.rev}`),
    paragraph(`Owner: ${m.userName(t.owner_id)} · Reviewer: ${m.userName(t.reviewer_id)}`),
    paragraph(`Start: ${t.start_date} · Due: ${t.due_date} · Hours: ${t.actual} / ${t.estimate}`),
    paragraph('Description & acceptance', 'h2'),
    paragraph(t.description),
    paragraph(t.acceptance),
    paragraph('Checklist', 'h2'),
    ...t.checks.map((c) => paragraph((c.done ? 'Complete: ' : 'Pending: ') + c.text)),
  ].join('');
}

export function ExportDialog({ id }: Props) {
  const m = useModel();
  const t = m.task(id)!;
  const word = () =>
    download(`<!doctype html><html><head><meta charset="utf-8"></head><body style="font:14px Arial">${taskReport(m, t)}</body></html>`, t.code + '.doc', 'application/msword');
  return (
    <Modal title={'Export · ' + t.code}>
      <Actions>
        <Btn onClick={word}>Word-compatible document</Btn>
        <Btn onClick={() => printReport(taskReport(m, t))}>Print / Save PDF</Btn>
        <Btn onClick={() => download(JSON.stringify({ format: 'RHAI task reference', task: t }, null, 2), t.code + '.json', 'application/json')}>Task JSON</Btn>
        <Btn onClick={() => exportTasksCSV(m, m.tasks)}>Excel-compatible CSV (all tasks)</Btn>
      </Actions>
      <p>Word export uses HTML .doc format. PDF uses your browser’s print dialog.</p>
    </Modal>
  );
}
