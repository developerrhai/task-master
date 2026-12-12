// Super Admin console: the companies that bought the product.
import { useQuery } from '@tanstack/react-query';
import { signOut } from '@/app/AppLayout';
import { DialogHost, Modal } from '@/components/dialog';
import { Field, num, Select, text } from '@/components/fields';
import { Actions, Btn, Table } from '@/components/ui';
import { session } from '@/lib/session';
import { openDialog } from '@/lib/uiStore';
import { http } from '@/services/apiClient';
import { workspaceApi } from '@/services/work.service';
import type { Company } from '@/types';

function CompanyForm() {
  return (
    <Modal
      title="New company"
      onSubmit={(f) =>
        http.post('/platform/companies', {
          code: text(f, 'code'),
          name: text(f, 'name'),
          max_users: num(f, 'max_users'),
          admin_name: text(f, 'admin_name'),
          admin_email: text(f, 'admin_email'),
          admin_password: String(f.get('admin_password')),
        })
      }
    >
      <div className="egrid">
        <Field label="Company code (used to sign in)" name="code" required maxLength={32} />
        <Field label="Company name" name="name" required />
        <Field label="User limit" name="max_users" type="number" defaultValue={25} required />
        <Field label="Administrator name" name="admin_name" required />
        <Field label="Administrator email" name="admin_email" type="email" required />
        <Field label="Initial password (10+ letters and numbers)" name="admin_password" type="password" required autoComplete="new-password" />
      </div>
    </Modal>
  );
}

function EditCompany({ company }: { company: Company }) {
  return (
    <Modal
      title={'Edit ' + company.code}
      onSubmit={(f) => http.put(`/platform/companies/${company.id}`, { name: text(f, 'name'), status: text(f, 'status'), max_users: num(f, 'max_users') })}
    >
      <div className="egrid">
        <Field label="Company name" name="name" defaultValue={company.name} required />
        <Field label="User limit" name="max_users" type="number" defaultValue={company.max_users} required />
        <Select label="Status (suspended companies cannot sign in)" name="status" list={['active', 'suspended']} value={company.status} empty={null} />
      </div>
    </Modal>
  );
}

export function PlatformPage() {
  const me = session((s) => s.user)!;
  const companies = useQuery({ queryKey: ['companies'], queryFn: workspaceApi.companies });
  return (
    <div className="app" id="app" style={{ display: 'block' }}>
      <header className="top">
        <div className="crumb">
          RHAI / Super Admin<b>Companies</b>
        </div>
        <div className="top-right">
          <div className="account">
            <div className="user-text">
              <b>{me.name}</b>
              <small>Super Admin</small>
            </div>
          </div>
          <Btn className="quiet" onClick={signOut}>
            Sign out
          </Btn>
        </div>
      </header>
      <main className="main">
        <section id="eng">
          <Actions>
            <Btn className="primary" onClick={() => openDialog(<CompanyForm />)}>
              ＋ New company
            </Btn>
          </Actions>
          <Table
            headers={['Company', 'Code', 'Active users', 'Status', 'Since', 'Action']}
            empty={companies.isLoading ? 'Loading…' : (companies.error?.message ?? 'No companies yet.')}
            rows={(companies.data ?? []).map((c) => ({
              key: c.id,
              cells: [
                <b>{c.name}</b>,
                c.code,
                `${c.users} / ${c.max_users}`,
                <span className={'etag' + (c.status === 'suspended' ? ' danger' : '')}>{c.status}</span>,
                new Date(c.created_at).toLocaleDateString('en-IN'),
                <Btn onClick={() => openDialog(<EditCompany company={c} />)}>Edit</Btn>,
              ],
            }))}
          />
        </section>
        <DialogHost />
      </main>
    </div>
  );
}
