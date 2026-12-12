import { Btn } from '@/components/ui';
import { useModel } from '@/lib/model';
import { act } from '@/lib/query';
import { openDialog } from '@/lib/uiStore';
import { taskApi } from '@/services/task.service';
import type { Task } from '@/types';
import { EmailDialog, ExportDialog, FilesDialog, RevertDialog } from './TaskDialogs';
import { openDetail } from './TaskDetail';
import { openTaskForm } from './TaskForm';

export function RowActions({ task: t }: { task: Task }) {
  const m = useModel();
  const reviewer = t.reviewer_id === m.me.id;
  return (
    <div className="task-actions">
      <Btn onClick={() => openDetail(t.id)}>View</Btn>
      {m.canEdit(t) && <Btn onClick={() => openTaskForm(t.id)}>Edit</Btn>}
      <Btn onClick={() => openDialog(<FilesDialog id={t.id} />)}>Files / Share</Btn>
      <Btn onClick={() => openDialog(<EmailDialog id={t.id} />)}>Email</Btn>
      <Btn onClick={() => openDialog(<ExportDialog id={t.id} />)}>Export ▾</Btn>
      {m.canEdit(t) && t.status !== 'Done' && (
        <Btn className="primary" onClick={() => act(() => taskApi.transition(t.id, 'forward'))}>
          Move Forward
        </Btn>
      )}
      {t.status === 'Review' && t.owner_id !== m.me.id && (m.manager || reviewer) && (
        <Btn className="approve-action" onClick={() => act(() => taskApi.transition(t.id, 'approve'), 'Revision approved')}>
          Approve
        </Btn>
      )}
      {(m.manager || reviewer || t.owner_id === m.me.id) && t.status !== 'Backlog' && (
        <Btn className="return-action" onClick={() => openDialog(<RevertDialog id={t.id} />)}>
          Revert Back
        </Btn>
      )}
    </div>
  );
}
