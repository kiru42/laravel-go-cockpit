import { Form, router } from '@inertiajs/react';
import AppLayout, { Section } from '@/layouts/AppLayout';
import { t as tr } from '@/lib/i18n';

interface Bookmark {
    n: number;
    title: string;
    url: string;
    site: string;
    folder: string[];
    pin: boolean;
}
interface Group {
    path: string[];
    items: Bookmark[];
}

const send = (data: Record<string, string | number>) => router.post('/bookmarks', data, { preserveScroll: true });
const button =
    'flex min-h-10 min-w-10 items-center justify-center rounded-lg border-2 border-ink bg-panel px-2 text-[13px] disabled:opacity-30';
const name = (path: string[]) => (path.length ? path.join(' / ') : tr('Sans dossier'));
const key = (path: string[]) => path.join('\n');

function Row({ b, groups }: { b: Bookmark; groups: Group[] }) {
    const ref = { n: b.n, item: b.url };
    return (
        <li className="flex flex-wrap items-center gap-2 border-b border-line py-1.5 last:border-0">
            <a href={b.url} target="_blank" rel="noopener noreferrer" className="min-w-0 flex-1 truncate text-[14.5px]">
                {b.title} <span className="text-[12.5px] text-muted">{b.site}</span>
            </a>
            <button
                type="button"
                aria-pressed={b.pin}
                aria-label={`${tr(b.pin ? 'Désépingler :' : 'Épingler :')} ${b.title}`}
                className={`${button} ${b.pin ? 'bg-done' : ''}`}
                onClick={() => send({ action: 'pin', ...ref })}
            >
                ★
            </button>
            <select
                aria-label={`${tr('Déplacer :')} ${b.title}`}
                className="min-h-10 max-w-40 rounded-lg border-2 border-ink bg-panel px-1 text-[13px]"
                value={key(b.folder)}
                onChange={(e) => send({ action: 'move', folder: e.target.value, ...ref })}
            >
                {groups
                    .filter((g) => g.path.length > 0)
                    .map((g) => (
                        <option key={key(g.path)} value={key(g.path)}>
                            {name(g.path)}
                        </option>
                    ))}
            </select>
            <button type="button" className={button} onClick={() => send({ action: 'archive', ...ref })}>
                {tr('Archiver')}
            </button>
            <button
                type="button"
                aria-label={`${tr('Supprimer :')} ${b.title}`}
                className={button}
                onClick={() => send({ action: 'delete', ...ref })}
            >
                ✕
            </button>
        </li>
    );
}

export default function BookmarksIndex({ pinned, groups }: { pinned: Bookmark[]; groups: Group[] }) {
    const box = 'rounded-xl border-2 border-ink bg-panel p-3 shadow-hard-sm';
    return (
        <AppLayout title={tr('Favoris')} eyebrow={tr('Ressources')}>
            <Form
                action="/bookmarks"
                method="post"
                resetOnSuccess
                options={{ preserveScroll: true }}
                transform={(data) => ({ ...data, action: 'add' })}
                className="mb-8 flex flex-wrap gap-2"
            >
                <input
                    name="url"
                    required
                    maxLength={2048}
                    placeholder="https://…"
                    aria-label={tr('Lien')}
                    className="min-h-10 min-w-48 flex-1 rounded-lg border-2 border-ink bg-panel px-3 text-[14.5px]"
                />
                <input
                    name="title"
                    maxLength={300}
                    placeholder={tr('Titre (facultatif)')}
                    aria-label={tr('Titre')}
                    className="min-h-10 min-w-40 flex-1 rounded-lg border-2 border-ink bg-panel px-3 text-[14.5px]"
                />
                <select
                    name="folder"
                    aria-label={tr('Dossier')}
                    defaultValue=""
                    className="min-h-10 rounded-lg border-2 border-ink bg-panel px-2 text-[14.5px]"
                >
                    <option value="">{tr('Boîte de réception')}</option>
                    {groups
                        .filter((g) => g.path.length > 0)
                        .map((g) => (
                            <option key={key(g.path)} value={key(g.path)}>
                                {name(g.path)}
                            </option>
                        ))}
                </select>
                <button type="submit" className="min-h-10 rounded-lg border-2 border-ink bg-accent px-3 font-semibold">
                    {tr('Ajouter')}
                </button>
            </Form>
            {pinned.length > 0 && (
                <Section n={1} title={tr('Épinglés')} count={pinned.length}>
                    <ul className={box}>
                        {pinned.map((b) => (
                            <Row key={`p-${b.n}`} b={b} groups={groups} />
                        ))}
                    </ul>
                </Section>
            )}
            {groups
                .filter((g) => g.items.length > 0)
                .map((g, i) => (
                    <Section key={key(g.path)} n={i + 2} title={name(g.path)} count={g.items.length}>
                        <ul className={box}>
                            {g.items.map((b) => (
                                <Row key={b.n} b={b} groups={groups} />
                            ))}
                        </ul>
                    </Section>
                ))}
        </AppLayout>
    );
}
