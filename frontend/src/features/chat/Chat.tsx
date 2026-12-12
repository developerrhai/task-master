// One conversation per project, with up to three resized images per message.
import { useQuery } from '@tanstack/react-query';
import { useEffect, useRef, useState, type FormEvent } from 'react';
import { Modal } from '@/components/dialog';
import { options } from '@/components/fields';
import { Btn, Note } from '@/components/ui';
import { openDetail } from '@/features/tasks/TaskDetail';
import { download } from '@/lib/export';
import { useModel } from '@/lib/model';
import { act, reload } from '@/lib/query';
import { openDialog, ui } from '@/lib/uiStore';
import { ApiError, http } from '@/services/apiClient';
import { workspaceApi } from '@/services/work.service';
import type { ChatMessage } from '@/types';

interface Draft {
  file: Blob;
  name: string;
  url: string;
}

/** Resized to 1200 px JPEG in the browser so uploads stay small. */
async function encode(file: File): Promise<Draft> {
  if (!['image/png', 'image/jpeg', 'image/webp'].includes(file.type) || file.size > 10_000_000) throw new Error('Choose a PNG, JPG or WebP smaller than 10 MB.');
  const source = await createImageBitmap(file);
  const scale = Math.min(1, 1200 / Math.max(source.width, source.height));
  const canvas = document.createElement('canvas');
  canvas.width = Math.max(1, Math.round(source.width * scale));
  canvas.height = Math.max(1, Math.round(source.height * scale));
  const ctx = canvas.getContext('2d')!;
  ctx.fillStyle = '#fff';
  ctx.fillRect(0, 0, canvas.width, canvas.height);
  ctx.drawImage(source, 0, 0, canvas.width, canvas.height);
  source.close();
  const jpeg = (quality: number) =>
    new Promise<Blob>((ok, fail) => canvas.toBlob((b) => (b ? ok(b) : fail(new Error('Could not read the image.'))), 'image/jpeg', quality));
  let out = await jpeg(0.76);
  if (out.size > 180_000) out = await jpeg(0.5);
  if (out.size > 400_000) throw new Error('Image is too detailed. Choose a smaller version.');
  return { file: out, name: file.name.slice(0, 180), url: URL.createObjectURL(out) };
}

function useObjectUrl(blob: Blob | undefined) {
  const [url, setUrl] = useState('');
  useEffect(() => {
    if (!blob) return;
    const next = URL.createObjectURL(blob);
    setUrl(next);
    return () => URL.revokeObjectURL(next);
  }, [blob]);
  return url;
}

function ImageDialog({ name, blob }: { name: string; blob: Blob }) {
  const url = useObjectUrl(blob);
  return (
    <Modal title={name}>
      {url && <img style={{ maxWidth: '100%', maxHeight: '65vh', objectFit: 'contain' }} src={url} alt={name} />}
      <p>
        <Btn onClick={() => download(blob, name.replace(/\.[^.]+$/, '') + '.jpg', 'image/jpeg')}>Download image</Btn>
      </p>
    </Modal>
  );
}

/** Images are behind the sign-in, so they are fetched and shown as object URLs. */
function ChatImage({ message, index, name }: { message: string; index: number; name: string }) {
  const image = useQuery({
    queryKey: ['chat-image', message, index],
    queryFn: () => http.blob(`/chat/messages/${message}/images/${index}`),
    staleTime: Infinity,
  });
  const url = useObjectUrl(image.data);
  return (
    <button type="button" className="chat-thumbnail" onClick={() => openDialog(<ImageDialog name={name} blob={image.data!} />)} disabled={!image.data}>
      {url && <img src={url} alt={name} />}
      <span>{name}</span>
    </button>
  );
}

export function ChatView() {
  const m = useModel();
  const chosen = ui((s) => s.chatProject);
  const rooms = m.manager
    ? m.projects
    : m.projects.filter((p) => p.owner_id === m.me.id || m.tasks.some((t) => t.project_id === p.id && (t.owner_id === m.me.id || t.reviewer_id === m.me.id)));
  const current = rooms.find((p) => p.id === chosen) ?? rooms[0];
  const counts = useQuery({ queryKey: ['chat-rooms'], queryFn: workspaceApi.chatRooms, refetchInterval: 15_000 });

  if (!current)
    return (
      <div className="epanel">
        <h3>No project conversations yet</h3>
        <p>Create a project or join a project task to start chatting.</p>
      </div>
    );

  return (
    <>
      <Note>Project conversations are shared with everyone working on the project.</Note>
      <div className="chat-layout">
        <aside className="chat-rooms">
          <h3>Project chats</h3>
          {rooms.map((p) => (
            <button type="button" key={p.id} className={'chat-room' + (p.id === current.id ? ' selected' : '')} onClick={() => ui.setState({ chatProject: p.id })}>
              <b>{p.name}</b>
              <small>
                {p.code} · {counts.data?.find((r) => r.project_id === p.id)?.messages ?? 0} messages
              </small>
            </button>
          ))}
        </aside>
        <Conversation key={current.id} projectId={current.id} closed={current.phase === 'Closed'} />
      </div>
    </>
  );
}

function Conversation({ projectId, closed }: { projectId: string; closed: boolean }) {
  const m = useModel();
  const messages = useQuery({ queryKey: ['chat', projectId], queryFn: () => workspaceApi.chat(projectId), refetchInterval: 10_000 });
  const [search, setSearch] = useState('');
  const [text, setText] = useState('');
  const [task, setTask] = useState('');
  const [reply, setReply] = useState<ChatMessage | null>(null);
  const [images, setImages] = useState<Draft[]>([]);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const stream = useRef<HTMLDivElement>(null);
  const all = messages.data ?? [];
  const shown = all.filter((x) => !search || [x.text, x.by, ...x.images.map((i) => i.name)].join(' ').toLowerCase().includes(search.toLowerCase()));

  useEffect(() => {
    stream.current?.scrollTo(0, stream.current.scrollHeight);
  }, [all.length]);

  async function addImages(files: File[]) {
    setError('');
    setBusy(true);
    try {
      if (images.length + files.length > 3) throw new Error('Choose up to 3 images per message.');
      const next = await Promise.all(files.map(encode));
      setImages((current) => [...current, ...next]);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  }

  async function post(e?: FormEvent) {
    e?.preventDefault();
    if (busy) return;
    if (!text.trim() && !images.length) return setError('Write a message or add an image.');
    const body = new FormData();
    body.set('text', text.trim());
    body.set('task_id', task);
    body.set('reply_to', reply?.id ?? '');
    images.forEach((i) => body.append('images', i.file, i.name));
    setBusy(true);
    setError('');
    try {
      await http.post(`/chat/projects/${projectId}/messages`, body);
      setText('');
      setTask('');
      setReply(null);
      images.forEach((i) => URL.revokeObjectURL(i.url));
      setImages([]);
      await reload();
    } catch (err) {
      setError(err instanceof ApiError ? err.detail : (err as Error).message);
    } finally {
      setBusy(false);
    }
  }

  const excerpt = (x: ChatMessage) => (x.deleted ? 'Message removed' : x.text.slice(0, 140) || 'Image');

  return (
    <div className="chat-panel">
      <header className="chat-header">
        <div>
          <b>{m.projectName(projectId)}</b>
          <small>Project discussion &amp; design evidence</small>
        </div>
        <Btn onClick={() => reload()}>Refresh</Btn>
      </header>
      <label className="chat-search">
        Search this conversation
        <input value={search} onChange={(e) => setSearch(e.target.value)} placeholder="Message, sender or image name" />
      </label>
      <div className="chat-stream" role="log" aria-label="Project messages" ref={stream}>
        {shown.length ? (
          shown.map((x) => {
            const quoted = all.find((y) => y.id === x.reply_to);
            const linked = x.task_id ? m.task(x.task_id) : undefined;
            return (
              <article className={'chat-message' + (x.user_id === m.me.id ? ' mine' : '')} key={x.id}>
                <div className="chat-meta">
                  <b>{x.by}</b>
                  <time>{new Date(x.at).toLocaleString('en-IN')}</time>
                </div>
                {quoted && (
                  <blockquote>
                    Reply to {quoted.by}: {excerpt(quoted)}
                  </blockquote>
                )}
                {linked && (
                  <div>
                    <Btn onClick={() => openDetail(linked.id)}>{linked.code}</Btn>
                  </div>
                )}
                <p className="chat-text">{x.deleted ? 'Message removed by sender' : x.text}</p>
                <div className="chat-images">
                  {x.images.map((i, n) => (
                    <ChatImage key={n} message={x.id} index={n} name={i.name} />
                  ))}
                </div>
                {!x.deleted && (
                  <div className="chat-message-actions">
                    <Btn onClick={() => setReply(x)}>Reply</Btn>
                    {x.user_id === m.me.id && (
                      <Btn onClick={() => confirm('Remove this message and its images? A removal marker will remain.') && act(() => http.del(`/chat/messages/${x.id}`))}>Remove</Btn>
                    )}
                  </div>
                )}
              </article>
            );
          })
        ) : (
          <div className="chat-empty">{messages.isLoading ? 'Loading…' : search ? 'No matching messages.' : 'Start the conversation. Share an update, drawing or site photo.'}</div>
        )}
      </div>
      {closed ? (
        <Note>Closed project conversations are read-only.</Note>
      ) : (
        <form className="chat-compose" onSubmit={post}>
          {reply && (
            <div className="chat-replying">
              Replying to {reply.by} <Btn onClick={() => setReply(null)}>Cancel reply</Btn>
            </div>
          )}
          <label>
            Message
            <textarea
              value={text}
              maxLength={4000}
              rows={3}
              placeholder="Share progress, ask a question or add a design note…"
              onChange={(e) => setText(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) {
                  e.preventDefault();
                  void post();
                }
              }}
            />
          </label>
          <div className="chat-compose-row">
            <label>
              Link task (optional)
              <select value={task} onChange={(e) => setTask(e.target.value)}>
                <option value="">No task link</option>
                {options(m.tasks.filter((t) => t.project_id === projectId).map((t) => ({ id: t.id, name: `${t.code} · ${t.title}` })))}
              </select>
            </label>
            <label className="chat-upload">
              ＋ Add images
              <input
                type="file"
                accept="image/png,image/jpeg,image/webp"
                multiple
                onChange={(e) => {
                  const files = [...(e.target.files ?? [])];
                  e.target.value = '';
                  if (files.length) void addImages(files);
                }}
              />
            </label>
          </div>
          <div className="chat-draft-images">
            {images.map((i, n) => (
              <div key={i.url}>
                <img src={i.url} alt={i.name} />
                <span>{i.name}</span>
                <Btn onClick={() => setImages(images.filter((_, k) => k !== n))}>Remove</Btn>
              </div>
            ))}
          </div>
          <p className="help-small">PNG, JPG or WebP · Up to 3 per message. Images are resized to 1200 px. Keep originals separately.</p>
          <div className="error" role="alert">
            {error}
          </div>
          <div className="chat-send-row">
            <small>Enter for a new line · Ctrl/⌘ + Enter to post</small>
            <button type="submit" className="primary" disabled={busy}>
              Post message
            </button>
          </div>
        </form>
      )}
    </div>
  );
}
