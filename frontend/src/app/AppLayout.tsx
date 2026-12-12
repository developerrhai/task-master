import { useMemo, useState } from 'react';
import { DialogHost } from '@/components/dialog';
import { Btn } from '@/components/ui';
import { NAVIGATION, ROLE_LABEL } from '@/config/navigation';
import { openTaskForm } from '@/features/tasks/TaskForm';
import { createModel, ModelContext } from '@/lib/model';
import { useWorkspaceQuery } from '@/lib/query';
import { session } from '@/lib/session';
import { ui } from '@/lib/uiStore';
import { http } from '@/services/apiClient';
import { ViewBody } from './ViewBody';

export async function signOut() {
  await http.post('/auth/logout').catch(() => undefined);
  history.pushState(null, '', '/');
  ui.setState({ view: 'Overview' });
  session.getState().signOut();
}

export function AppLayout() {
  const me = session((s) => s.user)!;
  const view = ui((s) => s.view);
  const [menu, setMenu] = useState(false);
  const workspace = useWorkspaceQuery();
  const model = useMemo(() => (workspace.data ? createModel(workspace.data, me) : null), [workspace.data, me]);
  const initials = me.name.split(' ').map((x) => x[0]).slice(0, 2).join('');

  return (
    <div className="app" id="app">
      <aside className={'sidebar' + (menu ? ' show' : '')}>
        <div className="brand">
          <div className="logo">RH</div>
          <div>
            <b>RHAI Task Manager</b>
            <small>ADVANCED EDITION</small>
          </div>
        </div>
        <nav aria-label="Workspace navigation">
          {NAVIGATION.map(([group, entries]) => (
            <div key={group}>
              <div className="navgroup">{group}</div>
              {entries.map(([name, icon]) => (
                <button
                  key={name}
                  type="button"
                  className={'snav' + (name === view ? ' active' : '')}
                  onClick={() => {
                    setMenu(false);
                    ui.getState().go(name);
                  }}
                >
                  <span>{icon}</span>
                  <span>{name}</span>
                </button>
              ))}
            </div>
          ))}
        </nav>
        <div className="foot">
          {me.company_name.toUpperCase()}
          <br />
          Saved to your company workspace
          <br />
          Use Reports → Backup for a copy.
        </div>
      </aside>
      <div className="workspace">
        <header className="top">
          <button type="button" className="quiet mobileMenu" onClick={() => setMenu(!menu)} aria-label="Toggle navigation">
            ☰
          </button>
          <div className="crumb">
            RHAI / Task workspace<b>{view}</b>
          </div>
          <div className="top-right">
            <input
              placeholder="Search tasks…"
              aria-label="Search tasks"
              onKeyDown={(e) => {
                if (e.key !== 'Enter') return;
                const q = e.currentTarget.value;
                ui.setState((s) => ({ filter: { ...s.filter, q }, page: 0 }));
                ui.getState().go('Tasks');
              }}
            />
            <div className="account">
              <div className="avatar">{initials}</div>
              <div className="user-text">
                <b>{me.name}</b>
                <small>{ROLE_LABEL[me.role]}</small>
              </div>
            </div>
            <Btn className="quiet" onClick={signOut}>
              Sign out
            </Btn>
          </div>
        </header>
        <main className="main" id="main" onClick={() => menu && setMenu(false)}>
          {model ? (
            <ModelContext.Provider value={model}>
              <section id="eng">
                <div className="eh">
                  <div>
                    <small>TASK &amp; PROJECT MANAGEMENT</small>
                    <h1>{view === 'Overview' ? 'Your workspace, at a glance' : view}</h1>
                    <p>{view === 'Overview' ? 'Track delivery, focus your team and keep work moving.' : 'Plan clearly. Track progress. Close work with evidence.'}</p>
                  </div>
                  {model.manager && (
                    <Btn className="primary" onClick={() => openTaskForm()}>
                      ＋ New task
                    </Btn>
                  )}
                </div>
                <ViewBody view={view} />
                <p className="muted" style={{ marginTop: 20 }}>
                  Company: {me.company_code} • {me.name}
                </p>
              </section>
              <DialogHost />
            </ModelContext.Provider>
          ) : (
            <div className="boot">
              {workspace.isError ? (
                <span>
                  {workspace.error.message} <Btn onClick={() => workspace.refetch()}>Try again</Btn>
                </span>
              ) : (
                'Loading workspace…'
              )}
            </div>
          )}
        </main>
      </div>
    </div>
  );
}
