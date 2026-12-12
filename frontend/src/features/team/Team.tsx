import { Modal } from '@/components/dialog';
import { Field, Select, text } from '@/components/fields';
import { Actions, Btn, Note, Table, Tag } from '@/components/ui';
import { ROLE_LABEL } from '@/config/navigation';
import { useModel } from '@/lib/model';
import { act } from '@/lib/query';
import { openDialog, toast } from '@/lib/uiStore';
import { teamApi } from '@/services/planning.service';
import type { User } from '@/types';

const PASSWORD_HINT = '10+ characters with letters and numbers';
const password = (f: FormData, k = 'password') => String(f.get(k) ?? '');

function AddMember() {
  const m = useModel();
  const roles = [{ id: 'engineer', name: 'Engineer' }, { id: 'manager', name: 'Manager' }, ...(m.me.role === 'admin' ? [{ id: 'admin', name: 'Administrator' }] : [])];
  return (
    <Modal title="Add team member" onSubmit={(f) => teamApi.add({ name: text(f, 'name'), email: text(f, 'email'), role: text(f, 'role'), password: password(f) })}>
      <div className="egrid">
        <Field label="Full name" name="name" required />
        <Field label="Email address" name="email" type="email" required />
        <Select label="Role" name="role" list={roles} value="engineer" empty={null} />
        <Field label={`Initial password (${PASSWORD_HINT})`} name="password" type="password" autoComplete="new-password" required />
      </div>
    </Modal>
  );
}

function ResetPassword({ user }: { user: User }) {
  return (
    <Modal title={'Reset password · ' + user.name} onSubmit={(f) => teamApi.resetPassword(user.id, password(f))}>
      <div className="egrid">
        <Field label={`New password (${PASSWORD_HINT})`} name="password" type="password" autoComplete="new-password" required />
      </div>
    </Modal>
  );
}

function ChangePassword() {
  return (
    <Modal
      title="Change your password"
      onSubmit={async (f) => {
        await teamApi.changePassword(password(f, 'old'), password(f));
        toast('Password changed');
      }}
    >
      <div className="egrid">
        <Field label="Current password" name="old" type="password" autoComplete="current-password" required />
        <Field label={`New password (${PASSWORD_HINT})`} name="password" type="password" autoComplete="new-password" required />
      </div>
    </Modal>
  );
}

function ContactForm({ user }: { user: User }) {
  return (
    <Modal
      title={'Notification contact · ' + user.name}
      onSubmit={(f) => teamApi.contact(user.id, { email: text(f, 'email'), phone: text(f, 'phone'), notify_email: text(f, 'notify') === 'Yes' })}
    >
      <div className="egrid">
        <Field label="Email" name="email" type="email" defaultValue={user.email} required />
        <Field label="WhatsApp number with country code" name="phone" type="tel" defaultValue={user.phone} />
        <Select label="Email notifications" name="notify" list={['No', 'Yes']} value={user.notify_email ? 'Yes' : 'No'} empty={null} />
      </div>
      <Note>The email address is also the sign-in name. The WhatsApp number is used only for drafts you send yourself.</Note>
    </Modal>
  );
}

export function TeamView() {
  const m = useModel();
  return (
    <>
      <Actions>
        {m.manager && (
          <Btn className="primary" onClick={() => openDialog(<AddMember />)}>
            Add team member
          </Btn>
        )}
        <Btn onClick={() => openDialog(<ChangePassword />)}>Change my password</Btn>
      </Actions>
      <Note>Administrators and managers manage projects and approvals; engineers update their own tasks.</Note>
      <Table
        headers={['Name', 'Email', 'Role', 'Open tasks', 'Account', 'Actions']}
        rows={m.users.map((u) => ({
          key: u.id,
          cells: [
            u.name,
            u.email,
            ROLE_LABEL[u.role],
            m.tasks.filter((t) => t.owner_id === u.id && t.status !== 'Done').length,
            <Tag>{u.status}</Tag>,
            m.manager && (u.role !== 'admin' || m.me.role === 'admin') ? (
              <>
                {u.id !== m.me.id && (
                  <>
                    <Btn onClick={() => act(() => teamApi.toggle(u.id))}>{u.status === 'Active' ? 'Deactivate' : 'Activate'}</Btn>
                    <Btn onClick={() => openDialog(<ResetPassword user={u} />)}>Reset password</Btn>
                  </>
                )}
                <Btn onClick={() => openDialog(<ContactForm user={u} />)}>Contact details</Btn>
              </>
            ) : u.id === m.me.id ? (
              'Current user'
            ) : (
              '—'
            ),
          ],
        }))}
      />
    </>
  );
}
