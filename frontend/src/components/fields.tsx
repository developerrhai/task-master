// Uncontrolled inputs read back through FormData, as in the prototype.
import type { InputHTMLAttributes } from 'react';

export type Option = string | { id: string; name: string };

export const options = (list: readonly Option[]) =>
  list.map((x) => {
    const [value, label] = typeof x === 'string' ? [x, x] : [x.id, x.name];
    return (
      <option key={value} value={value}>
        {label}
      </option>
    );
  });

export function Field({ label, type = 'text', ...rest }: { label: string } & InputHTMLAttributes<HTMLInputElement>) {
  return (
    <label>
      {label}
      <input type={type} {...(type === 'number' ? { min: 0, step: 'any' } : {})} {...rest} />
    </label>
  );
}

export function Select({ label, name, list, value = '', required, empty = 'Select…' }: {
  label: string;
  name: string;
  list: readonly Option[];
  value?: string;
  required?: boolean;
  empty?: string | null;
}) {
  return (
    <label>
      {label}
      <select name={name} required={required} defaultValue={value}>
        {empty !== null && <option value="">{empty}</option>}
        {options(list)}
      </select>
    </label>
  );
}

export const TextArea = ({ label, name, value = '', required }: { label: string; name: string; value?: string; required?: boolean }) => (
  <label className="full">
    {label}
    <textarea name={name} defaultValue={value} required={required} />
  </label>
);

export function MultiSelect({ label, name, list, value }: { label: string; name: string; list: { id: string; name: string }[]; value: string[] }) {
  return (
    <label className="full">
      {label}
      <select multiple name={name} size={5} defaultValue={value}>
        {options(list)}
      </select>
    </label>
  );
}

export const text = (f: FormData, k: string) => String(f.get(k) ?? '').trim();
export const num = (f: FormData, k: string) => Number(f.get(k) ?? 0);
export const optional = (f: FormData, k: string) => text(f, k) || null;
