// Milestones, risks, change control and the document register.
import type { ReactNode } from 'react';
import { Modal } from '@/components/dialog';
import { Field, MultiSelect, num, optional, Select, text, TextArea } from '@/components/fields';
import { Actions, Btn, Note, Table, Tag } from '@/components/ui';
import { PHASES, PRIORITIES } from '@/config/navigation';
import { addDays, money, useModel, type Model } from '@/lib/model';
import { act } from '@/lib/query';
import { openDialog, ui } from '@/lib/uiStore';
import { planningApi } from '@/services/planning.service';
import type { Change, Doc, Milestone, Risk } from '@/types';

const itemOptions = (m: Model) => m.items.map((i) => ({ id: i.id, name: `${i.code} · ${i.name}` }));
const taskOptions = (m: Model) => m.tasks.map((t) => ({ id: t.id, name: `${t.code} · ${t.title}` }));

/** Fields every register entry shares. */
function Common({ record }: { record?: { title: string; project_id: string; owner_id: string } }) {
  const m = useModel();
  return (
    <>
      <Field label="Title" name="title" defaultValue={record?.title} required />
      <Select label="Project" name="project_id" list={m.projects} value={record?.project_id ?? (ui.getState().filter.project || m.projects[0]?.id)} required />
      <Select label="Responsible owner" name="owner_id" list={m.activeUsers} value={record?.owner_id ?? m.me.id} required />
    </>
  );
}

const common = (f: FormData) => ({ title: text(f, 'title'), project_id: text(f, 'project_id'), owner_id: text(f, 'owner_id') });

function Register({ kind, record, children, body, save }: {
  kind: string;
  record?: { id: string };
  children: ReactNode;
  body: (f: FormData) => object;
  save: (id: string | undefined, body: unknown) => Promise<unknown>;
}) {
  const m = useModel();
  if (!m.projects.length) return <Modal title={'New ' + kind}>Create a project first.</Modal>;
  return (
    <Modal title={(record ? 'Edit ' : 'New ') + kind} onSubmit={(f) => save(record?.id, { ...common(f), ...body(f) })}>
      <div className="egrid">{children}</div>
    </Modal>
  );
}

function MilestoneForm({ record: x }: { record?: Milestone }) {
  const m = useModel();
  return (
    <Register
      kind="milestone"
      record={x}
      save={planningApi.saveMilestone}
      body={(f) => ({ due_date: text(f, 'due_date'), stage: text(f, 'stage'), status: text(f, 'status'), task_ids: f.getAll('task_ids').map(String), criteria: text(f, 'criteria') })}
    >
      <Common record={x} />
      <Field label="Target date" name="due_date" type="date" defaultValue={x?.due_date ?? addDays(m.today, 7)} required />
      <Select label="Stage gate" name="stage" list={PHASES} value={x?.stage ?? 'Detailed design'} empty={null} />
      <Select label="Status" name="status" list={['Planned', 'In progress', 'Complete']} value={x?.status ?? 'Planned'} empty={null} />
      <MultiSelect label="Required tasks (Ctrl / Cmd to select)" name="task_ids" list={taskOptions(m)} value={x?.task_ids ?? []} />
      <TextArea label="Acceptance / exit criteria" name="criteria" value={x?.criteria} />
    </Register>
  );
}

function RiskForm({ record: x }: { record?: Risk }) {
  const m = useModel();
  const scale = ['1', '2', '3', '4', '5'];
  return (
    <Register
      kind="risk / issue"
      record={x}
      save={planningApi.saveRisk}
      body={(f) => ({
        due_date: text(f, 'due_date'), task_id: optional(f, 'task_id'), category: text(f, 'category'), probability: num(f, 'probability'), impact: num(f, 'impact'),
        blocking: text(f, 'blocking') === 'Yes', status: text(f, 'status'), description: text(f, 'description'), mitigation: text(f, 'mitigation'),
      })}
    >
      <Common record={x} />
      <Field label="Target resolution date" name="due_date" type="date" defaultValue={x?.due_date ?? addDays(m.today, 7)} required />
      <Select label="Linked task" name="task_id" list={taskOptions(m)} value={x?.task_id ?? ''} empty="Project-wide" />
      <Select label="Category" name="category" list={['Design', 'Manufacturing', 'Quality', 'Schedule', 'Supplier', 'Safety']} value={x?.category ?? 'Design'} empty={null} />
      <Select label="Probability (1 low, 5 high)" name="probability" list={scale} value={String(x?.probability ?? 3)} empty={null} />
      <Select label="Impact (1 low, 5 high)" name="impact" list={scale} value={String(x?.impact ?? 3)} empty={null} />
      <Select label="Block task completion" name="blocking" list={['No', 'Yes']} value={x?.blocking ? 'Yes' : 'No'} empty={null} />
      <Select label="Status" name="status" list={['Open', 'Mitigating', 'Closed']} value={x?.status ?? 'Open'} empty={null} />
      <TextArea label="Risk description" name="description" value={x?.description} />
      <TextArea label="Mitigation / closure evidence" name="mitigation" value={x?.mitigation} />
    </Register>
  );
}

function ChangeForm({ record: x }: { record?: Change }) {
  const m = useModel();
  return (
    <Register
      kind="engineering change request"
      record={x}
      save={planningApi.saveChange}
      body={(f) => ({
        item_id: text(f, 'item_id'), due_date: text(f, 'due_date'), from_rev: text(f, 'from_rev'), to_rev: text(f, 'to_rev'), priority: text(f, 'priority'),
        cost: num(f, 'cost'), days: Math.round(num(f, 'days')), reason: text(f, 'reason'), impact_text: text(f, 'impact_text'), evidence: text(f, 'evidence'),
      })}
    >
      <Common record={x} />
      <Select label="Affected part / assembly" name="item_id" list={itemOptions(m)} value={x?.item_id ?? ''} required />
      <Field label="Requested completion" name="due_date" type="date" defaultValue={x?.due_date ?? addDays(m.today, 7)} required />
      <Field label="Current revision" name="from_rev" defaultValue={x?.from_rev} required />
      <Field label="Proposed revision" name="to_rev" defaultValue={x?.to_rev} required />
      <Select label="Priority" name="priority" list={PRIORITIES} value={x?.priority ?? 'Medium'} empty={null} />
      <Field label="Estimated cost impact (INR)" name="cost" type="number" defaultValue={x?.cost ?? 0} />
      <Field label="Schedule impact (days)" name="days" type="number" step={1} defaultValue={x?.days ?? 0} />
      <TextArea label="Reason for change" name="reason" value={x?.reason} required />
      <TextArea label="Affected fit / function / documents" name="impact_text" value={x?.impact_text} />
      <TextArea label="Implementation and verification evidence" name="evidence" value={x?.evidence} />
      <p className="full note">Approval records the change decision. Reopen the item, update its revision and complete the engineering tasks before closing this request. Approved change scope is locked.</p>
    </Register>
  );
}

function DocumentForm({ record: x }: { record?: Doc }) {
  const m = useModel();
  return (
    <Register
      kind="document reference"
      record={x}
      save={planningApi.saveDocument}
      body={(f) => ({
        item_id: optional(f, 'item_id'), task_id: optional(f, 'task_id'), type: text(f, 'type'), number: text(f, 'number'),
        rev: text(f, 'rev'), url: text(f, 'url'), status: text(f, 'status'), notes: text(f, 'notes'),
      })}
    >
      <Common record={x} />
      <Select label="Linked part / assembly" name="item_id" list={itemOptions(m)} value={x?.item_id ?? ''} empty="Project document" />
      <Select label="Linked task" name="task_id" list={taskOptions(m)} value={x?.task_id ?? ''} empty="No task" />
      <Select
        label="Document type"
        name="type"
        list={['CAD model', 'Drawing', 'Calculation', 'Test report', 'Specification', 'Assembly instruction', 'Other']}
        value={x?.type ?? 'Drawing'}
        empty={null}
      />
      <Field label="Document number" name="number" defaultValue={x?.number} required />
      <Field label="Revision" name="rev" defaultValue={x?.rev ?? 'A'} required />
      <Field label="Document link (HTTPS)" name="url" type="url" defaultValue={x?.url} required />
      <Select label="Status" name="status" list={['Draft', 'Review', 'Approved', 'Obsolete']} value={x?.status ?? 'Draft'} empty={null} />
      <TextArea label="Description / review evidence" name="notes" value={x?.notes} />
    </Register>
  );
}

function NewButton({ label, form }: { label: string; form: ReactNode }) {
  const m = useModel();
  return (
    <Actions>
      {m.manager && <Btn onClick={() => openDialog(form)}>{label}</Btn>}
    </Actions>
  );
}

function EditButton({ form }: { form: ReactNode }) {
  const m = useModel();
  return m.manager ? <Btn onClick={() => openDialog(form)}>Edit</Btn> : null;
}

export function MilestonesView() {
  const m = useModel();
  return (
    <>
      <NewButton label="＋ New milestone" form={<MilestoneForm />} />
      <Table
        headers={['Milestone / project', 'Stage gate', 'Owner / date', 'Completion', 'Status', 'Action']}
        rows={m.milestones.map((x) => {
          const done = x.task_ids.filter((id) => m.task(id)?.status === 'Done').length;
          return {
            key: x.id,
            cells: [
              <>
                <b>{x.title}</b>
                <br />
                {m.projectName(x.project_id)}
              </>,
              x.stage,
              <>
                {m.userName(x.owner_id)}
                <br />
                {x.due_date}
              </>,
              `${done} / ${x.task_ids.length} tasks`,
              <>
                <Tag>{x.status}</Tag>
                {x.status === 'Complete' && done !== x.task_ids.length && (
                  <>
                    <br />
                    <span className="danger">Revalidation needed</span>
                  </>
                )}
              </>,
              <EditButton form={<MilestoneForm record={x} />} />,
            ],
          };
        })}
      />
    </>
  );
}

export function RisksView() {
  const m = useModel();
  return (
    <>
      <NewButton label="＋ New risk / issue" form={<RiskForm />} />
      <Note>Risk score = probability × impact. Scores 15–25 are high, 8–14 medium, 1–7 low. Open blocking risks prevent completion of linked tasks.</Note>
      <Table
        headers={['Risk / project', 'Owner / target', 'Score', 'Mitigation', 'Status', 'Action']}
        rows={m.risks.map((r) => ({
          key: r.id,
          cells: [
            <>
              <b>{r.title}</b>
              <br />
              {m.projectName(r.project_id)}
              {r.blocking && (
                <>
                  <br />
                  <Tag danger>Completion blocker</Tag>
                </>
              )}
            </>,
            <>
              {m.userName(r.owner_id)}
              <br />
              {r.due_date}
            </>,
            <Tag danger={r.probability * r.impact >= 15}>{`${r.probability * r.impact} / 25`}</Tag>,
            r.mitigation,
            r.status,
            <EditButton form={<RiskForm record={r} />} />,
          ],
        }))}
      />
    </>
  );
}

const NEXT: Record<string, [action: string, label: string][]> = {
  Draft: [['submit', 'Submit']],
  Submitted: [['approve', 'Approve'], ['reject', 'Reject']],
  Approved: [['implement', 'Implement']],
  Implementing: [['close', 'Close change']],
};

export function ChangesView() {
  const m = useModel();
  return (
    <>
      <NewButton label="＋ New engineering change" form={<ChangeForm />} />
      <Note>Draft → Submitted → Approved → Implementing → Closed. A different manager approves scope; closure verifies the proposed item revision and completed tasks.</Note>
      <Table
        headers={['Change request / item', 'Revision', 'Owner / due', 'Impact', 'Status', 'Actions']}
        rows={m.changes.map((c) => ({
          key: c.id,
          cells: [
            <>
              <b>{c.title}</b>
              <br />
              {m.itemName(c.item_id)}
            </>,
            `${c.from_rev} → ${c.to_rev}`,
            <>
              {m.userName(c.owner_id)}
              <br />
              {c.due_date}
            </>,
            <>
              {money(c.cost)}
              <br />
              {c.days} days
            </>,
            <Tag>{c.status}</Tag>,
            m.manager && (
              <>
                <EditButton form={<ChangeForm record={c} />} />
                {(NEXT[c.status] ?? []).map(([action, label]) => (
                  <Btn key={action} onClick={() => act(() => planningApi.decideChange(c.id, action))}>
                    {label}
                  </Btn>
                ))}
              </>
            ),
          ],
        }))}
      />
    </>
  );
}

export function DocumentsView() {
  const m = useModel();
  return (
    <>
      <NewButton label="＋ Register document" form={<DocumentForm />} />
      <Note>Document register stores HTTPS references and revision metadata. Files remain in your chosen document system; access permissions are managed there.</Note>
      <Table
        headers={['Document / revision', 'Project / item', 'Type', 'Owner', 'Status', 'Action']}
        rows={m.documents.map((d) => ({
          key: d.id,
          cells: [
            <>
              <b>
                {d.number} · {d.title}
              </b>
              <br />
              Rev {d.rev}
            </>,
            <>
              {m.projectName(d.project_id)}
              <br />
              {m.itemName(d.item_id)}
            </>,
            d.type,
            m.userName(d.owner_id),
            <Tag>{d.status}</Tag>,
            <>
              {d.url.startsWith('https://') && (
                <a href={d.url} target="_blank" rel="noopener noreferrer">
                  Open ↗
                </a>
              )}{' '}
              <EditButton form={<DocumentForm record={d} />} />
            </>,
          ],
        }))}
      />
    </>
  );
}
