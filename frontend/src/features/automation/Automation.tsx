// In-app notifications and the workflow automation rules.
import { Modal } from '@/components/dialog';
import { Field, num, Select, text } from '@/components/fields';
import { Actions, Btn, Note, Table, Tag } from '@/components/ui';
import { openDetail } from '@/features/tasks/TaskDetail';
import { shortTime, useModel } from '@/lib/model';
import { act } from '@/lib/query';
import { openDialog } from '@/lib/uiStore';
import { planningApi } from '@/services/planning.service';
import type { Notification } from '@/types';

export function NotificationsView() {
  const m = useModel();
  const list = m.manager ? m.notifications : m.notifications.filter((n) => n.user_id === m.me.id);

  // Drafts open in the user's own mail or WhatsApp; nothing is sent from here.
  function draft(n: Notification, channel: 'email' | 'whatsapp') {
    const u = m.user(n.user_id);
    if (channel === 'email') {
      if (!u?.email) return alert('Add an email address through Team → Contact details.');
      window.location.href = `mailto:${encodeURIComponent(u.email)}?subject=${encodeURIComponent('Task update: ' + n.code)}&body=${encodeURIComponent(n.message)}`;
    } else {
      if (!u?.phone) return alert('Add a WhatsApp number through Team → Contact details.');
      window.open(`https://wa.me/${u.phone}?text=${encodeURIComponent(n.message)}`, '_blank', 'noopener,noreferrer');
    }
  }

  return (
    <>
      <Actions>
        <Btn onClick={() => act(planningApi.runCheck, 'Reminders checked')}>Check reminders now</Btn>
        <Btn onClick={() => act(planningApi.markRead)}>Mark all read</Btn>
      </Actions>
      <Note>In-app reminders are created automatically. Email reminders are sent by the server to members who switched them on (Team → Contact details). Email and WhatsApp drafts open for manual sending.</Note>
      <Table
        headers={['Event / task', 'Recipient', 'Message', 'When', 'State', 'Actions']}
        rows={list.map((n) => ({
          key: n.id,
          cells: [
            <>
              <b>{n.kind}</b>
              <br />
              {n.code}
            </>,
            m.userName(n.user_id),
            n.message,
            shortTime(n.at),
            <>
              {n.read ? 'Read' : 'Unread'}
              <br />
              <span className="muted">{n.delivery}</span>
            </>,
            <>
              <Btn onClick={() => openDetail(n.task_id)}>Task</Btn>
              <Btn onClick={() => draft(n, 'email')}>Email draft</Btn>
              <Btn onClick={() => draft(n, 'whatsapp')}>WhatsApp draft</Btn>
            </>,
          ],
        }))}
      />
    </>
  );
}

function RulesForm() {
  const m = useModel();
  const a = m.settings.automation;
  const yesNo = (label: string, name: string, value: boolean) => <Select label={label} name={name} list={['Yes', 'No']} value={value ? 'Yes' : 'No'} empty={null} />;
  return (
    <Modal
      title="Workflow & reminder rules"
      onSubmit={(f) => {
        const yes = (k: string) => text(f, k) === 'Yes';
        return planningApi.saveSettings({
          tracking: m.settings.tracking,
          automation: {
            enabled: yes('enabled'), auto_start: yes('auto_start'), auto_review: yes('auto_review'), auto_complete: yes('auto_complete'),
            due_soon: Math.round(num(f, 'due_soon')), escalate_days: Math.round(num(f, 'escalate_days')),
          },
        });
      }}
    >
      <div className="egrid">
        {yesNo('Enable automation', 'enabled', a.enabled)}
        {yesNo('Start ready successor tasks', 'auto_start', a.auto_start)}
        {yesNo('Submit completed checklist for review', 'auto_review', a.auto_review)}
        {yesNo('Complete independently approved work', 'auto_complete', a.auto_complete)}
        <Field label="Due-soon reminder (days before)" name="due_soon" type="number" step={1} max={30} defaultValue={a.due_soon} required />
        <Field label="Escalate after overdue days" name="escalate_days" type="number" step={1} min={1} max={30} defaultValue={a.escalate_days} required />
      </div>
      <Note>Rules run when records change and every minute on the server. Approval, risk and assembly release checks still apply.</Note>
    </Modal>
  );
}

export function AutomationView() {
  const m = useModel();
  const a = m.settings.automation;
  return (
    <>
      <Actions>
        {m.manager && (
          <Btn className="primary" onClick={() => openDialog(<RulesForm />)}>
            Configure workflow rules
          </Btn>
        )}
        <Btn onClick={() => act(planningApi.runCheck, 'Workflow check completed')}>Run workflow check</Btn>
      </Actions>
      <Note>
        {a.enabled ? 'Automation ON' : 'Automation OFF'} · Successors {a.auto_start ? 'auto-start' : 'manual'} · Checklist {a.auto_review ? 'auto-review submission' : 'manual submission'} ·
        Approved work {a.auto_complete ? 'auto-completes' : 'completed manually'}
      </Note>
      <div className="workflow-strip">
        <span>Assigned</span>
        <b>→</b>
        <span>Predecessor complete</span>
        <b>→</b>
        <span>In progress</span>
        <b>→</b>
        <span>Review</span>
        <b>→</b>
        <span>Approved / Done</span>
      </div>
      <p className="help-small">Red = overdue / blocked · Blue = in progress · Purple = review · Green = done · Grey = backlog. Alerts use text labels as well as colour.</p>
      <Table
        headers={['Task', 'Predecessor checks', 'Next task(s)', 'Approval', 'State']}
        rows={m.tasks.map((t) => ({
          key: t.id,
          cells: [
            `${t.code} · ${t.title}`,
            t.deps.length
              ? t.deps.map((d) => (
                  <div key={d}>
                    {m.taskName(d)} · {m.task(d)?.status}
                  </div>
                ))
              : 'No predecessor',
            m.tasks.filter((x) => x.deps.includes(t.id)).map((x) => x.code).join(', ') || 'End of chain',
            t.approval ? (t.approved_rev === t.rev ? 'Approved' : 'Required') : 'Not required',
            <Tag>{t.status}</Tag>,
          ],
        }))}
      />
    </>
  );
}
