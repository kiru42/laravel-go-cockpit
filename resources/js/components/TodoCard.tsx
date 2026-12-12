import { Form, Link, router } from '@inertiajs/react';
import { t as tr } from '@/lib/i18n';
import { useState } from 'react';
import { enqueue } from '@/lib/outbox';
import type { Move, Todo } from '@/types/brain';

const PILL = {
    late: 'bg-late',
    today: 'bg-accent',
    next: 'bg-info',
    none: 'bg-panel',
};

export type Tone = keyof typeof PILL;

const field = 'min-h-10 w-full rounded-lg border-2 border-ink bg-panel px-3 text-[14.5px]';
const button = 'min-h-10 rounded-lg border-2 border-ink px-3 text-[13.5px] font-semibold';

export default function TodoCard({
    todo,
    tone,
    moves,
    today,
}: {
    todo: Todo;
    tone: Tone;
    moves: Move[];
    today: string;
}) {
    const [mode, setMode] = useState<'view' | 'edit' | 'move'>('view');
    const [queued, setQueued] = useState(false);
    // without network a tick waits on the device and goes out, in order, when the network is back
    const tick = () => {
        if (navigator.onLine) return post('/completions');
        enqueue(localStorage, { url: '/completions', data: ref, label: todo.text });
        setQueued(true);
        window.dispatchEvent(new Event('outbox'));
    };
    if (queued) return null;
    const ref = { id: todo.id, hash: todo.hash };
    const post = (url: string, extra: Record<string, string> = {}) =>
        router.post(url, { ...ref, ...extra }, { preserveScroll: true });

    return (
        <li className="flex min-h-[88px] flex-col justify-between gap-2 rounded-xl border-2 border-ink bg-panel p-3.5 shadow-hard-sm">
            <div className="flex items-start gap-3">
                <button
                    type="button"
                    aria-label={`${tr('Marquer comme faite :')} ${todo.text}`}
                    title={tr('Fait')}
                    className="mt-0.5 size-6 shrink-0 rounded-md border-2 border-ink bg-panel hover:bg-done"
                    onClick={tick}
                />
                <p className="text-[15px] leading-snug font-semibold">{todo.text}</p>
            </div>
            <div className="flex flex-wrap items-center gap-1.5 text-[12.5px]">
                {todo.dueLabel && (
                    <span className={`rounded-full border border-ink px-2 py-0.5 font-medium ${PILL[tone]}`}>
                        {tr(todo.dueLabel)}
                    </span>
                )}
                {todo.estLabel && (
                    <span className="rounded-full border border-line px-2 py-0.5 text-muted">{todo.estLabel}</span>
                )}
                <Link
                    href={`/notes?path=${encodeURIComponent(todo.file)}`}
                    className="ml-auto truncate text-muted hover:text-ink hover:underline"
                    title={todo.folderTitle}
                >
                    {todo.folderTitle}
                </Link>
            </div>
            <div className="flex gap-2">
                <button
                    type="button"
                    className={`${button} bg-panel`}
                    aria-expanded={mode === 'move'}
                    onClick={() => setMode(mode === 'move' ? 'view' : 'move')}
                >
                    {tr('Reporter à…')}
                </button>
                <button
                    type="button"
                    className={`${button} bg-panel`}
                    aria-expanded={mode === 'edit'}
                    onClick={() => setMode(mode === 'edit' ? 'view' : 'edit')}
                >
                    {tr('Modifier')}
                </button>
            </div>
            {mode === 'move' && (
                <div className="grid gap-2 border-t border-line pt-2">
                    {moves.map((m) => (
                        <button
                            key={m.day}
                            type="button"
                            className={`${button} flex justify-between bg-panel text-left`}
                            onClick={() => post('/postponements', { day: m.day })}
                        >
                            {tr(m.label)} <span className="font-normal text-muted">{tr(m.short)}</span>
                        </button>
                    ))}
                    <Form
                        action="/postponements"
                        method="post"
                        options={{ preserveScroll: true }}
                        transform={(data) => ({ ...data, ...ref })}
                        className="flex gap-2"
                    >
                        <input
                            type="date"
                            name="day"
                            min={today}
                            required
                            aria-label={tr('Choisir un jour')}
                            className={field}
                        />
                        <button type="submit" className={`${button} bg-accent`}>
                            {tr('Reporter')}
                        </button>
                    </Form>
                </div>
            )}
            {mode === 'edit' && (
                <Form
                    action="/todos"
                    method="put"
                    options={{ preserveScroll: true }}
                    transform={(data) => ({ ...data, ...ref })}
                    onSuccess={() => setMode('view')}
                    className="grid gap-2 border-t border-line pt-2"
                >
                    <label className="grid gap-1 text-[13px] font-medium">
                        {tr('Texte')}
                        <input name="text" defaultValue={todo.text} required className={field} />
                    </label>
                    <div className="grid grid-cols-2 gap-2">
                        <label className="grid gap-1 text-[13px] font-medium">
                            {tr('Échéance')}
                            <input name="due" defaultValue={todo.due} placeholder="2026-12-31" className={field} />
                        </label>
                        <label className="grid gap-1 text-[13px] font-medium">
                            {tr('Durée')}
                            <input name="est" defaultValue={todo.est} placeholder={tr('45m, 1h30')} className={field} />
                        </label>
                    </div>
                    <button type="submit" className={`${button} bg-accent`}>
                        {tr('Enregistrer')}
                    </button>
                </Form>
            )}
        </li>
    );
}

export function NewTodo({ folders }: { folders: { path: string; title: string }[] }) {
    return (
        <Form
            action="/todos"
            method="post"
            resetOnSuccess
            options={{ preserveScroll: true }}
            className="mb-8 grid gap-2 rounded-xl border-2 border-ink bg-panel p-3.5 shadow-hard-sm md:grid-cols-[2fr_1.2fr_1fr_0.7fr_auto] md:items-end"
        >
            <label className="grid gap-1 text-[13px] font-medium">
                {tr('Nouvelle todo')}
                <input name="text" required placeholder={tr('Appeler la banque')} className={field} />
            </label>
            <label className="grid gap-1 text-[13px] font-medium">
                {tr('Projet ou domaine')}
                <select name="folder" required className={field}>
                    {folders.map((f) => (
                        <option key={f.path} value={f.path}>
                            {f.title}
                        </option>
                    ))}
                </select>
            </label>
            <label className="grid gap-1 text-[13px] font-medium">
                {tr('Échéance')}
                <input name="due" placeholder="2026-12-31" className={field} />
            </label>
            <label className="grid gap-1 text-[13px] font-medium">
                {tr('Durée')}
                <input name="est" placeholder={tr('45m')} className={field} />
            </label>
            <button type="submit" className={`${button} bg-accent`}>
                {tr('Ajouter')}
            </button>
        </Form>
    );
}
