import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react';
import { reload } from '@/lib/query';
import { closeDialog, ui } from '@/lib/uiStore';
import { session } from '@/lib/session';
import { ApiError } from '@/services/apiClient';

export function DialogHost() {
  const dialog = ui((s) => s.dialog);
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    if (dialog && !el.open) el.showModal();
    if (!dialog && el.open) el.close();
  }, [dialog]);
  return (
    <dialog ref={ref} className="edialog" id="engineeringDialog" onCancel={closeDialog}>
      {dialog && <div key={dialog.key}>{dialog.node}</div>}
    </dialog>
  );
}

/** Dialog with header and footer. With onSubmit it is a form and shows "Save changes". */
export function Modal({ title, children, onSubmit, submitLabel = 'Save changes' }: {
  title: string;
  children: ReactNode;
  onSubmit?: (data: FormData) => unknown;
  submitLabel?: string;
}) {
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const name = session((s) => s.user?.name);

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (!onSubmit || busy) return;
    const data = new FormData(e.currentTarget);
    setBusy(true);
    setError('');
    const current = ui.getState().dialog?.key;
    try {
      await onSubmit(data);
      await reload();
      // The handler may have opened the next dialog; only close our own.
      if (ui.getState().dialog?.key === current) closeDialog();
    } catch (err) {
      setError(err instanceof ApiError ? err.detail : (err as Error).message);
      await reload();
    } finally {
      setBusy(false);
    }
  }

  return (
    <form onSubmit={submit}>
      <header>
        <b>{title}</b>
        <button type="button" onClick={closeDialog} aria-label="Close">
          ✕
        </button>
      </header>
      <div className="ebody">
        {children}
        <div className="error" role="alert">
          {error}
        </div>
      </div>
      <footer>
        <span className="muted">{name} · Engineering</span>
        <div>
          <button type="button" onClick={closeDialog}>
            Close
          </button>{' '}
          {onSubmit && (
            <button className="primary" type="submit" disabled={busy}>
              {submitLabel}
            </button>
          )}
        </div>
      </footer>
    </form>
  );
}
