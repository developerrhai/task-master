// The only place the menu is defined.
export const NAVIGATION: [string, [view: string, icon: string][]][] = [
  ['Workspace', [['Overview', '◫'], ['Portfolio', '▣'], ['Insights', '◎'], ['My Tasks', '✓'], ['Tasks', '☷'], ['Board', '▥'], ['Calendar', '▦'], ['Timeline', '↔'], ['Delivery tracker', '◎']]],
  ['Plan & deliver', [['Projects', '▣'], ['Chats', '◉'], ['Parts & assemblies', '◇'], ['Assembly tree', '⌘'], ['Milestones', '⚑'], ['Approvals', '✓']]],
  ['Control & report', [['Risks & issues', '!'], ['Change control', '↻'], ['Documents', '▤'], ['Workload', '▥'], ['Capacity calendar', '▦'], ['Templates', '▤'], ['Recurring tasks', '↻'], ['Timesheets', '◷'], ['Notifications', '!'], ['Automation', '↻'], ['Reports', '▧'], ['Activity', '≡']]],
  ['Workspace setup', [['Team', '♙'], ['Workflow guide', '?']]],
];

export const VIEWS = NAVIGATION.flatMap(([, items]) => items.map(([view]) => view));
export const slug = (view: string) => view.toLowerCase().replace(/[^a-z]+/g, '-');

export const STATUSES = ['Backlog', 'In progress', 'Review', 'Blocked', 'Done'] as const;
export const TYPES = ['General', 'Design', 'Part', 'Assembly'];
export const PRIORITIES = ['Low', 'Medium', 'High', 'Critical'];
export const PHASES = ['Requirements', 'Concept design', 'Detailed design', 'Validation', 'Release', 'Closed'];
export const PALETTE: Record<string, string> = {
  Backlog: '#8492a6',
  'In progress': '#2377c8',
  Review: '#9a68c5',
  Blocked: '#df5362',
  Done: '#26a27e',
};
export const ROLE_LABEL: Record<string, string> = { admin: 'Administrator', manager: 'Manager', engineer: 'Engineer' };
