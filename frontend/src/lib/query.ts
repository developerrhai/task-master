import { QueryClient, useQuery } from '@tanstack/react-query';
import { ApiError } from '@/services/apiClient';
import { workspaceApi } from '@/services/work.service';
import { toast } from './uiStore';

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 15_000,
      retry: (count, err) => !(err instanceof ApiError && err.status < 500) && count < 2,
    },
  },
});

export const reload = () => queryClient.invalidateQueries();

/** Run one change, then refresh. Errors are shown and never leave the screen half updated. */
export async function act(fn: () => Promise<unknown>, success?: string): Promise<boolean> {
  try {
    await fn();
    if (success) toast(success);
    return true;
  } catch (e) {
    alert(e instanceof ApiError ? e.detail : (e as Error).message);
    return false;
  } finally {
    await reload();
  }
}

// The server applies reminders and automation every minute; the page picks them up.
export const useWorkspaceQuery = () =>
  useQuery({ queryKey: ['workspace'], queryFn: workspaceApi.load, refetchInterval: 60_000 });
