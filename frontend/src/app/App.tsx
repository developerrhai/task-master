import { useEffect, useState } from 'react';
import { LoginPage } from '@/features/auth/LoginPage';
import { PlatformPage } from '@/features/platform/PlatformPage';
import { queryClient } from '@/lib/query';
import { session } from '@/lib/session';
import { ui } from '@/lib/uiStore';
import { refreshSession } from '@/services/apiClient';
import { AppLayout } from './AppLayout';

export function App() {
  const user = session((s) => s.user);
  const message = ui((s) => s.message);
  const [ready, setReady] = useState(false);

  // A page reload restores the session from the refresh cookie.
  useEffect(() => {
    refreshSession()
      .catch(() => false)
      .finally(() => setReady(true));
  }, []);

  // Nothing from one account may linger for the next.
  useEffect(() => {
    if (!user) {
      queryClient.clear();
      ui.setState({ dialog: null, chosen: new Set(), filter: { q: '', project: '', owner: '', status: '', type: '' }, chatProject: '' });
    }
  }, [user]);

  return (
    <>
      {!ready ? <div className="boot">Loading workspace…</div> : !user ? <LoginPage /> : user.platform ? <PlatformPage /> : <AppLayout />}
      <div className={'toast' + (message ? ' show' : '')} role="status">
        {message}
      </div>
    </>
  );
}
