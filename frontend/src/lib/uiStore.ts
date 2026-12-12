// Screen state that survives switching views: filters, selection, open dialog, toast.
import type { ReactNode } from 'react';
import { create } from 'zustand';
import { VIEWS, slug } from '@/config/navigation';

export interface Filter {
  q: string;
  project: string;
  owner: string;
  status: string;
  type: string;
}

export const NO_FILTER: Filter = { q: '', project: '', owner: '', status: '', type: '' };

const viewFromPath = () => VIEWS.find((v) => slug(v) === location.pathname.slice(1)) ?? 'Overview';

interface UI {
  view: string;
  filter: Filter;
  due: string;
  sort: string;
  size: number;
  page: number;
  chosen: ReadonlySet<string>;
  month: string;
  from: string;
  to: string;
  chatProject: string;
  dialog: { key: number; node: ReactNode } | null;
  message: string;
  set: (patch: Partial<Omit<UI, 'set' | 'go'>>) => void;
  go: (view: string) => void;
}

export const ui = create<UI>((set) => ({
  view: viewFromPath(),
  filter: NO_FILTER,
  due: '',
  sort: 'due',
  size: 25,
  page: 0,
  chosen: new Set<string>(),
  month: new Date().toISOString().slice(0, 7),
  from: '',
  to: '',
  chatProject: '',
  dialog: null,
  message: '',
  set,
  go: (view) => {
    history.pushState(null, '', view === 'Overview' ? '/' : '/' + slug(view));
    set({ view, dialog: null });
  },
}));

window.addEventListener('popstate', () => ui.setState({ view: viewFromPath(), dialog: null }));

let dialogKey = 0;
export const openDialog = (node: ReactNode) => ui.setState({ dialog: { key: ++dialogKey, node } });
export const closeDialog = () => ui.setState({ dialog: null });

let toastTimer = 0;
export function toast(message: string) {
  ui.setState({ message });
  clearTimeout(toastTimer);
  toastTimer = window.setTimeout(() => ui.setState({ message: '' }), 3500);
}
