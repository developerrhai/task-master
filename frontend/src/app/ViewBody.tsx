import type { ComponentType } from 'react';
import { AutomationView, NotificationsView } from '@/features/automation/Automation';
import { ChatView } from '@/features/chat/Chat';
import { AssemblyTreeView, ItemsView } from '@/features/items/Items';
import { Overview } from '@/features/overview/Overview';
import { RecurringView, TemplatesView } from '@/features/planning/Planning';
import { PortfolioView, ProjectsView } from '@/features/projects/Projects';
import { ChangesView, DocumentsView, MilestonesView, RisksView } from '@/features/registers/Registers';
import { CapacityView, InsightsView, WorkloadView } from '@/features/reports/Insights';
import { ActivityView, ReportsView, TimesheetsView } from '@/features/reports/Reports';
import { GuideView } from '@/features/team/Guide';
import { TeamView } from '@/features/team/Team';
import { Board, Calendar, Timeline } from '@/features/tasks/Planners';
import { ApprovalsView, MyTasksView, TasksView, TrackerView } from '@/features/tasks/TaskViews';

const SCREENS: Record<string, ComponentType> = {
  Overview,
  Portfolio: PortfolioView,
  Insights: InsightsView,
  'My Tasks': MyTasksView,
  Tasks: TasksView,
  Board,
  Calendar,
  Timeline,
  'Delivery tracker': TrackerView,
  Projects: ProjectsView,
  Chats: ChatView,
  'Parts & assemblies': ItemsView,
  'Assembly tree': AssemblyTreeView,
  Milestones: MilestonesView,
  Approvals: ApprovalsView,
  'Risks & issues': RisksView,
  'Change control': ChangesView,
  Documents: DocumentsView,
  Workload: WorkloadView,
  'Capacity calendar': CapacityView,
  Templates: TemplatesView,
  'Recurring tasks': RecurringView,
  Timesheets: TimesheetsView,
  Notifications: NotificationsView,
  Automation: AutomationView,
  Reports: ReportsView,
  Activity: ActivityView,
  Team: TeamView,
  'Workflow guide': GuideView,
};

export function ViewBody({ view }: { view: string }) {
  const Screen = SCREENS[view] ?? Overview;
  return <Screen />;
}
