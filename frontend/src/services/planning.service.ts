// Projects, items, registers, templates, team and settings.
import { http } from './apiClient';

/** Create when there is no id, otherwise update. */
const save = (base: string) => (id: string | undefined, body: unknown) => (id ? http.put(`${base}/${id}`, body) : http.post(base, body));

export const planningApi = {
  saveProject: save('/projects'),
  deleteProject: (id: string) => http.del(`/projects/${id}`),
  workflow: (projectId: string, body: unknown) => http.post(`/projects/${projectId}/workflow`, body),
  saveItem: save('/items'),
  deleteItem: (id: string) => http.del(`/items/${id}`),
  saveMilestone: save('/milestones'),
  saveRisk: save('/risks'),
  saveChange: save('/changes'),
  decideChange: (id: string, action: string) => http.post(`/changes/${id}/decision`, { action }),
  saveDocument: save('/documents'),
  addTemplate: (body: unknown) => http.post('/templates', body),
  addRecurring: (body: unknown) => http.post('/recurring', body),
  toggleRecurring: (id: string) => http.post(`/recurring/${id}/toggle`),
  saveSettings: (body: unknown) => http.put('/settings', body),
  runCheck: () => http.post('/workspace/check'),
  loadDemo: () => http.post('/workspace/demo'),
  markRead: () => http.post('/notifications/read'),
};

export const teamApi = {
  add: (body: unknown) => http.post('/users', body),
  contact: (id: string, body: unknown) => http.put(`/users/${id}/contact`, body),
  toggle: (id: string) => http.post(`/users/${id}/toggle`),
  resetPassword: (id: string, password: string) => http.post(`/users/${id}/password`, { password }),
  changePassword: (old: string, password: string) => http.put('/me/password', { old, password }),
  capacity: (capacity: Record<string, number>) => http.put('/capacity', { capacity }),
};
