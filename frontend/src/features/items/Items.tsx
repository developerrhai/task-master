import type { ReactNode } from 'react';
import { Modal } from '@/components/dialog';
import { Field, num, optional, Select, text, TextArea } from '@/components/fields';
import { Actions, Btn, Note, Table, Tag } from '@/components/ui';
import { useModel } from '@/lib/model';
import { act } from '@/lib/query';
import { openDialog } from '@/lib/uiStore';
import { planningApi } from '@/services/planning.service';

export const openItemForm = (id?: string) => openDialog(<ItemForm id={id} />);

function ItemForm({ id }: { id?: string }) {
  const m = useModel();
  const i = m.item(id ?? null);
  if (!m.projects.length) return <Modal title="New part / assembly">Create a project first.</Modal>;
  const d = i?.details;
  return (
    <Modal
      title={i ? 'Edit part / assembly' : 'New part / assembly'}
      onSubmit={(f) =>
        planningApi.saveItem(id, {
          code: text(f, 'code'), name: text(f, 'name'), project_id: text(f, 'project_id'), parent_id: optional(f, 'parent_id'), type: text(f, 'type'),
          qty: num(f, 'qty'), unit: text(f, 'unit'), rev: text(f, 'rev'), status: text(f, 'status'),
          details: {
            material: text(f, 'material'), drawing: text(f, 'drawing'), source: text(f, 'source'), process: text(f, 'process'), tolerance: text(f, 'tolerance'),
            finish: text(f, 'finish'), weight: num(f, 'weight'), cost: num(f, 'cost'), supplier: text(f, 'supplier'), inspection: text(f, 'inspection'), notes: text(f, 'notes'),
          },
          version: i?.version ?? 0,
        })
      }
    >
      <div className="egrid">
        <Field label="Part / assembly code" name="code" defaultValue={i?.code} required />
        <Field label="Name" name="name" defaultValue={i?.name} required />
        <Select label="Project" name="project_id" list={m.projects} value={i?.project_id ?? m.projects[0]!.id} required />
        <Select label="Type" name="type" list={['Part', 'Assembly']} value={i?.type ?? 'Part'} empty={null} />
        <Select
          label="Parent assembly"
          name="parent_id"
          list={m.items.filter((x) => x.type === 'Assembly' && x.id !== id).map((x) => ({ id: x.id, name: `${x.code} · ${x.name}` }))}
          value={i?.parent_id ?? ''}
          empty="Top-level item"
        />
        <Field label="Quantity in parent" name="qty" type="number" defaultValue={i?.qty ?? 1} required />
        <Field label="Unit" name="unit" defaultValue={i?.unit ?? 'Nos'} required />
        <Field label="Material / specification" name="material" defaultValue={d?.material} />
        <Field label="Drawing number" name="drawing" defaultValue={d?.drawing} />
        <Field label="Revision" name="rev" defaultValue={i?.rev ?? 'A'} required />
        <Select label="Release status" name="status" list={['Draft', 'In design', 'Review', 'Released']} value={i?.status ?? 'Draft'} empty={null} />
        <Select label="Make / buy" name="source" list={['Make', 'Buy', 'Subcontract']} value={d?.source || 'Make'} empty={null} />
        <Field label="Manufacturing process" name="process" defaultValue={d?.process} />
        <Field label="Tolerance / GD&T reference" name="tolerance" defaultValue={d?.tolerance} />
        <Field label="Surface finish / coating" name="finish" defaultValue={d?.finish} />
        <Field label="Weight per item (kg)" name="weight" type="number" defaultValue={d?.weight ?? 0} />
        <Field label="Indicative unit cost (INR)" name="cost" type="number" defaultValue={d?.cost ?? 0} />
        <Field label="Supplier / manufacturer" name="supplier" defaultValue={d?.supplier} />
        <TextArea label="Inspection / acceptance requirements" name="inspection" value={d?.inspection} />
        <TextArea label="Engineering notes" name="notes" value={d?.notes} />
      </div>
    </Modal>
  );
}

export function ItemsView() {
  const m = useModel();
  return (
    <>
      <Actions>
        {m.manager && (
          <Btn className="primary" onClick={() => openItemForm()}>
            Add part / assembly
          </Btn>
        )}
      </Actions>
      <Note>Engineering structure only: quantities describe parts in the parent assembly. Release requires completed linked tasks and released child items. This register does not issue inventory or production orders.</Note>
      <Table
        headers={['Code / name', 'Project', 'Type / parent', 'Material / quantity', 'Drawing / revision', 'Release', 'Action']}
        rows={m.items.map((i) => ({
          key: i.id,
          cells: [
            <>
              <b>{i.code}</b>
              <br />
              {i.name}
            </>,
            m.projectName(i.project_id),
            <>
              {i.type}
              <br />
              {m.itemName(i.parent_id)}
            </>,
            <>
              {i.details.material}
              <br />
              {i.qty} {i.unit}
            </>,
            <>
              {i.details.drawing}
              <br />
              Rev {i.rev}
            </>,
            <Tag>{i.status}</Tag>,
            m.manager && (
              <>
                <Btn onClick={() => openItemForm(i.id)}>Edit</Btn>
                <Btn onClick={() => confirm(`Delete ${i.code}? This cannot be undone.`) && act(() => planningApi.deleteItem(i.id), 'Item deleted')}>Delete</Btn>
              </>
            ),
          ],
        }))}
      />
    </>
  );
}

export function AssemblyTreeView() {
  const m = useModel();
  const rows: { key: string; cells: ReactNode[] }[] = [];
  const walk = (parent: string | null, depth: number) =>
    m.items
      .filter((i) => i.parent_id === parent)
      .forEach((i) => {
        const linked = m.tasks.filter((t) => t.item_id === i.id);
        rows.push({
          key: i.id,
          cells: [
            <div style={{ paddingLeft: Math.min(depth, 12) * 20 }}>
              <span className="etag">{i.type === 'Assembly' ? 'ASM' : 'PART'}</span> <b>{i.code}</b> · {i.name}
            </div>,
            m.projectName(i.project_id),
            `${i.qty} ${i.unit}`,
            i.details.material,
            i.rev,
            `${linked.filter((t) => t.status === 'Done').length} / ${linked.length}`,
            i.status,
            <Btn onClick={() => openItemForm(i.id)}>Specifications</Btn>,
          ],
        });
        walk(i.id, depth + 1);
      });
  walk(null, 0);
  return (
    <>
      <Actions>{m.manager && <Btn onClick={() => openItemForm()}>Add item</Btn>}</Actions>
      <Note>Indented product structure · Quantities are per immediate parent. Expand the specifications to record tolerances, finish, process and source.</Note>
      <Table headers={['Assembly / part', 'Project', 'Quantity', 'Material', 'Revision', 'Tasks done', 'Release', 'Action']} rows={rows} empty="No parts or assemblies yet." />
    </>
  );
}
