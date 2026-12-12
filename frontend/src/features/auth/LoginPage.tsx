import { useState, type FormEvent } from 'react';
import { session } from '@/lib/session';
import { ApiError, http } from '@/services/apiClient';
import type { Me } from '@/types';

const FEATURES = ['Plan ownership, priorities and dependencies', 'Track effort, blockers and due dates', 'Review evidence and release with confidence'];

export function LoginPage() {
  const platform = location.pathname === '/platform';
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    const company = String(f.get('company') ?? '').trim();
    setBusy(true);
    setError('');
    try {
      const out = await http.post<{ access_token: string; user: Me }>('/auth/login', {
        company_code: platform ? '' : company,
        email: String(f.get('email')).trim(),
        password: String(f.get('password')),
      });
      if (company) localStorage.setItem('tm_company', company);
      session.getState().signIn(out);
    } catch (err) {
      setError(err instanceof ApiError ? err.detail : 'Cannot reach the server. Check your connection and try again.');
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="login">
      <div className="login-story">
        <div className="brand">
          <div className="logo">RH</div>
          <div>
            <b>RHAI Task Manager</b>
            <small>PROFESSIONAL WORKSPACE</small>
          </div>
        </div>
        <div>
          <h1>
            Every task.
            <br />
            Every milestone.
            <br />
            Clearly tracked.
          </h1>
          <p>A focused workspace for your team’s projects, design deliverables, parts and assemblies.</p>
          <div className="features">
            {FEATURES.map((x, n) => (
              <div className="feature" key={x}>
                {`0${n + 1}\u00a0\u00a0\u00a0${x}`}
              </div>
            ))}
          </div>
        </div>
        <small>RHAI TECHNOLOGY · TASK &amp; PROJECT MANAGEMENT</small>
      </div>
      <div className="login-side">
        <form className="login-card" onSubmit={submit}>
          <h2>{platform ? 'Super Admin' : 'Welcome back'}</h2>
          <p>{platform ? 'Manage the companies using RHAI Task Manager.' : 'Sign in to your task workspace.'}</p>
          {!platform && (
            <>
              <label htmlFor="company">Company code</label>
              <input id="company" name="company" defaultValue={localStorage.getItem('tm_company') ?? ''} required autoComplete="organization" />
            </>
          )}
          <label htmlFor="email">Email address</label>
          <input id="email" name="email" type="email" required autoComplete="username" />
          <label htmlFor="password">Password</label>
          <input id="password" name="password" type="password" required autoComplete="current-password" />
          <button type="submit" className="submit" disabled={busy}>
            {busy ? 'Signing in…' : 'Sign in'}
          </button>
          <div className="error" role="alert">
            {error}
          </div>
          <p className="local-note">Forgot your password? Ask your company administrator to reset it.</p>
        </form>
      </div>
    </section>
  );
}
