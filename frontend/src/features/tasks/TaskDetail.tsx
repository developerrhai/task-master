import { useQuery } from '@tanstack/react-query';
import { Modal } from '@/components/dialog';
import { Actions, Btn, Facts, Tag } from '@/components/ui';
import { shortTime, useModel } from '@/lib/model';
import { act } from '@/lib/query';
import { closeDialog, openDialog } from '@/lib/uiStore';
import { taskApi } from '@/services/task.service';
import { workspaceApi } from '@/services/work.service';
import type { Task } from '@/types';
import { TemplateForm } from '@/features/planning/Planning';
import { RowActions } from './RowActions';
import { CheckInDialog, CommentDialog, DuplicateDialog, LogDialog, RevertDialog, StopTimerDialog } from './TaskDialogs';
import { openTaskForm } from './TaskForm';

export const openDetail = (id: string) => openDialog(<TaskDetail id={id} />);

function Execution({ task: t }: { task: Task }) {
  const m = useModel();
  const running = m.timerOn(t.id);
  const elapsed = running ? Math.max(0, Math.floor((Date.now() - Date.parse(running.started_at)) / 60_000)) : 0;
  const subtasks = m.tasks.filter((x) => x.parent_id === t.id);
  return (
    <>
      <h3>Execution tracking</h3>
      <Facts
        items={[
          ['Created', shortTime(t.created_at)],
          ['First started', shortTime(t.started_at)],
          ['Last updated', shortTime(t.updated_at)],
          ['Completed', shortTime(t.completed_at)],
          ['Baseline due', t.baseline_due],
          ['Current progress', t.progress + '%'],
        ]}
      />
      <p>{t.parent_id ? 'Parent: ' + m.taskName(t.parent_id) : 'Top-level task'}</p>
      <h3>Subtasks</h3>
      {subtasks.length ? (
        subtasks.map((x) => (
          <p key={x.id}>
            <Btn onClick={() => openDetail(x.id)}>
              {x.code} · {x.title}
            </Btn>{' '}
            <Tag>{x.status}</Tag>
          </p>
        ))
      ) : (
        <p className="muted">No subtasks. Select this task as a parent when adding a task.</p>
      )}
      <Actions>
        {m.canEdit(t) && (
          <Btn onClick={() => (running ? openDialog(<StopTimerDialog id={t.id} />) : act(() => taskApi.startTimer(t.id)))}>
            {running ? 'Stop timer & log time' : 'Start work timer'}
          </Btn>
        )}
        {running && <span className="time-live">{elapsed} minutes elapsed</span>}
        {m.canEdit(t) && <Btn onClick={() => openDialog(<CheckInDialog id={t.id} />)}>Check-in</Btn>}
      </Actions>
    </>
  );
}

function TaskDetail({ id }: { id: string }) {
  const m = useModel();
  const t = m.task(id);
  const detail = useQuery({ queryKey: ['task', id], queryFn: () => workspaceApi.task(id), enabled: !!t });
  if (!t) return <Modal title="Task">This task no longer exists.</Modal>;

  const logs = m.logs.filter((l) => l.task_id === id);
  const events = detail.data?.events ?? [];
  const comments = events.filter((e) => e.kind === 'comment');
  const history = events.filter((e) => e.kind === 'history').reverse();

  async function remove() {
    if (!confirm(`Delete ${t!.code}? This cannot be undone.`)) return;
    if (await act(() => taskApi.remove(t!.id), 'Task deleted')) closeDialog();
  }

  return (
    <Modal title={`${t.code} · ${t.title}`}>
      <RowActions task={t} />
      <Actions>
        {m.canEdit(t) && <Btn onClick={() => openTaskForm(t.id)}>Edit task</Btn>}
        {m.manager && (
          <>
            <Btn onClick={remove}>Delete</Btn>
            <Btn onClick={() => openDialog(<TemplateForm sourceId={t.id} />)}>Save as template</Btn>
            <Btn onClick={() => openDialog(<DuplicateDialog id={t.id} />)}>Duplicate task</Btn>
          </>
        )}
      </Actions>
      <p>
        <Tag>{t.type}</Tag>
        <Tag>{t.status}</Tag>
        <Tag>{t.priority}</Tag>
        <Tag>{'Revision ' + t.rev}</Tag>
      </p>
      <p>
        {m.projectName(t.project_id)} / {m.itemName(t.item_id)}
      </p>
      <p>{t.description || 'No description'}</p>
      <p>
        <b>Engineer:</b> {m.userName(t.owner_id)} · <b>Reviewer:</b> {t.reviewer_id ? m.userName(t.reviewer_id) : 'Unassigned'}
        <br />
        <b>Schedule:</b> {t.start_date} → {t.due_date} · <b>Hours:</b> {t.actual.toFixed(1)} / {t.estimate}
      </p>
      {t.url.startsWith('https://') && (
        <p>
          <a href={t.url} target="_blank" rel="noopener noreferrer">
            Open CAD / drawing reference ↗
          </a>
        </p>
      )}
      <h3>Engineering requirements</h3>
      <p>
        <b>Stage:</b> {t.stage || 'Detailed design'} · <b>Discipline:</b> {t.discipline || 'General'}
      </p>
      <p>
        <b>Acceptance:</b> {t.acceptance || 'Not recorded'}
      </p>
      {t.blocker && <p className="danger">Blocker: {t.blocker}</p>}
      <Execution task={t} />

      <h3>Predecessors</h3>
      <p>
        {t.deps.length
          ? t.deps.map((d) => (
              <span key={d}>
                {m.taskName(d)} ({m.task(d)?.status})<br />
              </span>
            ))
          : 'None'}
      </p>

      <h3>Completion checklist</h3>
      {t.checks.length ? (
        t.checks.map((c, i) => (
          <label className="echeck" key={i}>
            <input
              type="checkbox"
              checked={c.done}
              disabled={t.status === 'Done' || !m.canEdit(t)}
              onChange={(e) => act(() => taskApi.check(t.id, i, e.target.checked))}
            />
            {c.text}
          </label>
        ))
      ) : (
        <p className="muted">Add checklist items through Edit task.</p>
      )}

      <h3>Review &amp; release gate</h3>
      <p>
        {t.approval
          ? t.approved_rev === t.rev
            ? `Approved by ${t.approved_by} for revision ${t.rev}`
            : 'Approval pending for revision ' + t.rev
          : 'Manager has waived approval'}
      </p>
      <p className="muted">{t.gate.join(' · ') || 'All completion checks passed'}</p>
      <Actions>
        <Btn onClick={() => act(() => taskApi.transition(t.id, 'review'))}>Submit for review</Btn>
        <Btn onClick={() => act(() => taskApi.transition(t.id, 'approve'), 'Revision approved')}>Approve revision</Btn>
        <Btn onClick={() => openDialog(<RevertDialog id={t.id} />)}>Request changes</Btn>
        <Btn className="primary" onClick={() => act(() => taskApi.transition(t.id, 'complete'))}>
          Mark complete
        </Btn>
      </Actions>

      <h3>Time entries</h3>
      {logs.length ? (
        logs.map((l) => (
          <div className="elog" key={l.id}>
            {l.date} · {l.hours}h · {m.userName(l.user_id)}
            <br />
            {l.note}
          </div>
        ))
      ) : (
        <p className="muted">No time logged.</p>
      )}
      {m.canEdit(t) && <Btn onClick={() => openDialog(<LogDialog id={t.id} />)}>Log time</Btn>}

      <h3>Comments</h3>
      {comments.length ? (
        comments.map((c) => (
          <div className="elog" key={c.id}>
            <b>{c.by}</b> · {shortTime(c.at)}
            <br />
            {c.text}
          </div>
        ))
      ) : (
        <p className="muted">{detail.isLoading ? 'Loading…' : 'No comments yet.'}</p>
      )}
      <Btn onClick={() => openDialog(<CommentDialog id={t.id} />)}>Add comment</Btn>

      <h3>Revision &amp; decision history</h3>
      {history.map((h) => (
        <div className="elog" key={h.id}>
          {shortTime(h.at)} · {h.by}
          <br />
          {h.text}
        </div>
      ))}
    </Modal>
  );
}
