const STEPS: [string, string][] = [
  ['Define the project', 'enter customer, scope, owner, acceptance criteria, dates, labor budget and hourly rate.'],
  ['Build the product structure', 'add assemblies and child parts with drawing numbers, revisions, material, process, tolerance and inspection requirements.'],
  ['Plan work', 'use Project Summary → Generate workflow tasks, or add tasks individually. Assign an engineer and a separate reviewer.'],
  ['Set controls', 'link milestones, record risks and register drawing / calculation references.'],
  ['Execute', 'resolve predecessors, complete checklists, record evidence in comments and log actual hours.'],
  ['Review', 'submit the task; an assigned reviewer or manager approves the revision. Self-approval is blocked.'],
  ['Release', 'complete tasks, release child parts, then complete and release the parent assembly.'],
  ['Manage changes', 'draft → submit → independent manager approval → implementation. Reopen affected work, change the item revision, complete the tasks, close the change request, then release the item.'],
  ['Close and report', 'complete milestones, resolve risks and changes, close the project and print the project summary.'],
];

export function GuideView() {
  return (
    <div className="epanel">
      <div className="esection">STANDARD OPERATING WORKFLOW</div>
      <h3>From requirements to engineering release</h3>
      <ol style={{ lineHeight: 2.1 }}>
        {STEPS.map(([title, body]) => (
          <li key={title}>
            <b>{title}:</b> {body}
          </li>
        ))}
      </ol>
      <h3>Planning definitions</h3>
      <p>Project completion is completed tasks ÷ total tasks. Checklist progress describes checklist completion, not actual labor consumed. Workload distributes remaining estimated hours over planned calendar days. Costs shown are labor estimates based on the project rate; procurement and material expenses are excluded.</p>
      <h3>Roles and data</h3>
      <p>Administrators and managers plan projects and assignments; engineers update their own tasks. Managers manage release, deletion and capacity. Records are stored on the server, shared by your whole company and separated from every other company.</p>
    </div>
  );
}
