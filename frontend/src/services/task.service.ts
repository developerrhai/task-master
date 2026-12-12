import { http } from './apiClient';

export const taskApi = {
  create: (body: unknown) => http.post('/tasks', body),
  update: (id: string, body: unknown) => http.put(`/tasks/${id}`, body),
  remove: (id: string) => http.del(`/tasks/${id}`),
  transition: (id: string, action: string, extra: { target?: string; reason?: string } = {}) =>
    http.post(`/tasks/${id}/transition`, { action, ...extra }),
  check: (id: string, index: number, done: boolean) => http.post(`/tasks/${id}/checks`, { index, done }),
  comment: (id: string, textValue: string) => http.post(`/tasks/${id}/comments`, { text: textValue }),
  log: (id: string, body: unknown) => http.post(`/tasks/${id}/logs`, body),
  startTimer: (id: string) => http.post(`/tasks/${id}/timer/start`),
  stopTimer: (id: string, body: unknown) => http.post(`/tasks/${id}/timer/stop`, body),
  checkIn: (id: string, body: unknown) => http.post(`/tasks/${id}/checkins`, body),
  bulk: (body: unknown) => http.post('/tasks/bulk', body),
  importRows: (body: unknown) => http.post('/tasks/import', body),
  fromTemplate: (body: unknown) => http.post('/tasks/from-template', body),
  upload: (id: string, body: FormData) => http.post(`/tasks/${id}/files`, body),
  file: (id: string) => http.blob(`/files/${id}`),
  acknowledge: (id: string) => http.post(`/files/${id}/ack`),
};
