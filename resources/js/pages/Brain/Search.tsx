import { Link } from '@inertiajs/react';
import { t as tr } from '@/lib/i18n';
import AppLayout from '@/layouts/AppLayout';
import { BrainNav, noteHref } from './nav';

interface Props {
    q: string;
    scope: string;
    hits: { path: string; title: string; scope: string; snippet: string }[];
    counts: Record<string, number>;
}

const SCOPES = [
    ['all', 'Tout'],
    ['books', 'Livres'],
    ['sources', 'Sources'],
    ['projects', 'Projets'],
    ['areas', 'Domaines'],
] as const;

export default function BrainSearch({ q, scope, hits, counts }: Props) {
    return (
        <AppLayout title={tr('Recherche')} eyebrow={tr('Brain')}>
            <BrainNav current="" q={q} />
            <div role="group" aria-label={tr('Filtre')} className="mb-5 flex flex-wrap gap-2">
                {SCOPES.map(([k, label]) => (
                    <Link
                        key={k}
                        href={`/brain/search?q=${encodeURIComponent(q)}&scope=${k}`}
                        aria-current={scope === k ? 'true' : undefined}
                        className={`flex min-h-10 items-center rounded-full border-2 border-ink px-3 text-[13.5px] font-semibold ${
                            scope === k ? 'bg-ink text-bg' : 'bg-panel'
                        }`}
                    >
                        {tr(label)} · {counts[k] ?? 0}
                    </Link>
                ))}
            </div>
            {q.trim() === '' ? (
                <p className="text-[14.5px] text-muted">{tr("Tape un mot du titre ou du texte d'une note.")}</p>
            ) : hits.length === 0 ? (
                <p className="text-[14.5px] text-muted">Aucune note ne contient « {q} ».</p>
            ) : (
                <ul className="grid gap-2">
                    {hits.map((h) => (
                        <li key={h.path} className="rounded-xl border-2 border-ink bg-panel p-3 shadow-hard-sm">
                            <Link href={noteHref(h.path)} className="font-semibold hover:underline">
                                {h.title}
                            </Link>
                            {h.snippet && <p className="mt-1 line-clamp-2 text-[13.5px] text-muted">{h.snippet}</p>}
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
