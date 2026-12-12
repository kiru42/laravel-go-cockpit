import { Form, router } from '@inertiajs/react';
import { t as tr } from '@/lib/i18n';
import AppLayout, { Section } from '@/layouts/AppLayout';
import type { List } from '@/types/brain';

const send = (data: Record<string, string | number>) => router.post('/lists/items', data, { preserveScroll: true });
const button =
    'flex min-h-10 min-w-10 items-center justify-center rounded-lg border-2 border-ink bg-panel text-[15px] disabled:opacity-30';

export default function ListsIndex({ lists }: { lists: List[] }) {
    return (
        <AppLayout title={tr('Listes')} eyebrow={tr('Ressources')}>
            {lists.map((l, i) => (
                <Section key={l.file} n={i + 1} title={l.name} count={l.items.filter((it) => !it.done).length}>
                    <div className="rounded-xl border-2 border-ink bg-panel p-3 shadow-hard-sm">
                        <ul className="grid gap-1">
                            {l.items.map((it, k) => (
                                <li key={`${it.n}-${it.text}`} className="flex items-center gap-2">
                                    <button
                                        type="button"
                                        aria-pressed={it.done}
                                        aria-label={`${tr(it.done ? 'Décocher :' : 'Cocher :')} ${it.text}`}
                                        className={`${button} ${it.done ? 'bg-done' : ''}`}
                                        onClick={() => send({ file: l.file, action: 'toggle', n: it.n, item: it.text })}
                                    >
                                        {it.done ? '✓' : ''}
                                    </button>
                                    <span
                                        className={`flex-1 text-[14.5px] ${it.done ? 'text-muted line-through' : ''}`}
                                    >
                                        {it.text}
                                    </span>
                                    <button
                                        type="button"
                                        aria-label={`${tr('Monter :')} ${it.text}`}
                                        disabled={k === 0}
                                        className={button}
                                        onClick={() =>
                                            send({ file: l.file, action: 'move', n: it.n, to: it.n - 1, item: it.text })
                                        }
                                    >
                                        ↑
                                    </button>
                                    <button
                                        type="button"
                                        aria-label={`${tr('Descendre :')} ${it.text}`}
                                        disabled={k === l.items.length - 1}
                                        className={button}
                                        onClick={() =>
                                            send({ file: l.file, action: 'move', n: it.n, to: it.n + 1, item: it.text })
                                        }
                                    >
                                        ↓
                                    </button>
                                </li>
                            ))}
                        </ul>
                        <Form
                            action="/lists/items"
                            method="post"
                            resetOnSuccess
                            options={{ preserveScroll: true }}
                            transform={(data) => ({ ...data, file: l.file, action: 'add' })}
                            className="mt-2 flex gap-2"
                        >
                            <input
                                name="text"
                                required
                                maxLength={200}
                                placeholder={tr('Ajouter un élément')}
                                aria-label={`${tr('Ajouter à')} ${l.name}`}
                                className="min-h-10 w-full rounded-lg border-2 border-ink bg-panel px-3 text-[14.5px]"
                            />
                            <button
                                type="submit"
                                className="min-h-10 rounded-lg border-2 border-ink bg-accent px-3 font-semibold"
                            >
                                {tr('Ajouter')}
                            </button>
                        </Form>
                    </div>
                </Section>
            ))}
        </AppLayout>
    );
}
