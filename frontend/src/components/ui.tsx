// The prototype's building blocks: same element structure and class names.
import type { ButtonHTMLAttributes, ReactNode } from 'react';
import { PALETTE } from '@/config/navigation';

export function Btn({ children, className = '', ...rest }: ButtonHTMLAttributes<HTMLButtonElement>) {
  return (
    <button type="button" className={className} {...rest}>
      {children}
    </button>
  );
}

export const Actions = ({ children }: { children: ReactNode }) => <div className="eactions">{children}</div>;
export const Note = ({ children }: { children: ReactNode }) => <p className="note">{children}</p>;

/** Workflow statuses are coloured; every other tag keeps the default style. */
export function Tag({ children, danger }: { children: string; danger?: boolean }) {
  const color = PALETTE[children];
  return (
    <span className={'etag' + (danger ? ' danger' : '')} style={color ? { background: color + '19', color, border: `1px solid ${color}45` } : undefined}>
      {children}
    </span>
  );
}

export const Bar = ({ pct, color }: { pct: number; color?: string }) => (
  <div className="ebar">
    <i style={{ width: `${Math.min(100, pct)}%`, background: color }} />
  </div>
);

export function Table({ headers, rows, empty = 'No records yet. Add a record to begin.' }: { headers: ReactNode[]; rows: { key: string; cells: ReactNode[] }[]; empty?: string }) {
  return (
    <div className="etable">
      <table>
        <thead>
          <tr>
            {headers.map((h, i) => (
              <th key={i}>{h}</th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.length ? (
            rows.map((r) => (
              <tr key={r.key}>
                {r.cells.map((c, i) => (
                  <td key={i}>{c}</td>
                ))}
              </tr>
            ))
          ) : (
            <tr>
              <td colSpan={headers.length} className="empty">
                {empty}
              </td>
            </tr>
          )}
        </tbody>
      </table>
    </div>
  );
}

export const Metrics = ({ items }: { items: [label: string, value: ReactNode, hint: string][] }) => (
  <div className="emetrics">
    {items.map(([label, value, hint]) => (
      <div className="emetric" key={label}>
        <small>{label}</small>
        <b>{value}</b>
        <span className="muted">{hint}</span>
      </div>
    ))}
  </div>
);

export const Facts = ({ items }: { items: [string, ReactNode][] }) => (
  <div className="egrid">
    {items.map(([k, v]) => (
      <div key={k}>
        <span className="muted">{k}</span>
        <p>
          <b>{v}</b>
        </p>
      </div>
    ))}
  </div>
);
