import type { ChatMessage, Company, TaskEvent, TaskFile, Workspace } from '@/types';
import { http } from './apiClient';

export const workspaceApi = {
  load: () => http.get<Workspace>('/workspace'),
  task: (id: string) => http.get<{ events: TaskEvent[]; files: TaskFile[] }>(`/tasks/${id}`),
  chatRooms: () => http.get<{ project_id: string; messages: number }[]>('/chat/rooms'),
  chat: (project: string) => http.get<ChatMessage[]>(`/chat/projects/${project}/messages`),
  companies: () => http.get<Company[]>('/platform/companies'),
};
