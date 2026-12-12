export function download(content: BlobPart, name: string, type: string) {
  const url = URL.createObjectURL(new Blob([content], { type }));
  Object.assign(document.createElement('a'), { href: url, download: name }).click();
  setTimeout(() => URL.revokeObjectURL(url), 2000);
}

/** CSV with spreadsheet formula injection neutralised. */
export function downloadCSV(rows: unknown[][], name: string) {
  const cell = (v: unknown) => '"' + String(v ?? '').replace(/^[=+@\t\r-]/, "'$&").replace(/"/g, '""') + '"';
  download('﻿' + rows.map((r) => r.map(cell).join(',')).join('\r\n'), name, 'text/csv;charset=utf-8');
}

export function parseCSV(text: string): string[][] {
  const rows: string[][] = [];
  let row: string[] = [];
  let cell = '';
  let quoted = false;
  const push = () => {
    row.push(cell);
    cell = '';
    if (row.some((x) => x.trim())) rows.push(row);
    row = [];
  };
  text = text.replace(/^﻿/, '');
  for (let i = 0; i < text.length; i++) {
    const c = text[i]!;
    if (c === '"') {
      if (quoted && text[i + 1] === '"') {
        cell += '"';
        i++;
      } else if (!quoted && cell !== '') throw new Error('Unexpected quote in CSV field.');
      else quoted = !quoted;
    } else if (c === ',' && !quoted) {
      row.push(cell);
      cell = '';
    } else if ((c === '\n' || c === '\r') && !quoted) {
      if (c === '\r' && text[i + 1] === '\n') i++;
      push();
    } else cell += c;
  }
  if (quoted) throw new Error('Unclosed quoted CSV field.');
  push();
  return rows;
}

const escape = (v: unknown) =>
  String(v ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]!);

export const tableHTML = (headers: string[], rows: unknown[][]) =>
  `<table><thead><tr>${headers.map((h) => `<th>${escape(h)}</th>`).join('')}</tr></thead><tbody>${rows
    .map((r) => `<tr>${r.map((c) => `<td>${escape(c)}</td>`).join('')}</tr>`)
    .join('')}</tbody></table>`;

export const paragraph = (text: unknown, tag = 'p') => `<${tag}>${escape(text)}</${tag}>`;

/** Prints only the report: the stylesheet hides every other body child. `body` must be built with the helpers above. */
export function printReport(body: string) {
  document.getElementById('engPrint')?.remove();
  const el = document.createElement('div');
  el.id = 'engPrint';
  el.style.display = 'none';
  el.innerHTML = body;
  document.body.append(el);
  window.print();
}

export function chooseFile(accept: string, onFile: (f: File) => void) {
  const input = Object.assign(document.createElement('input'), { type: 'file', accept });
  input.onchange = () => input.files?.[0] && onFile(input.files[0]);
  input.click();
}
