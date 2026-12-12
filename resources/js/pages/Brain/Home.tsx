import { Link } from '@inertiajs/react';
import { t as tr } from '@/lib/i18n';
import AppLayout, { Section } from '@/layouts/AppLayout';
import { BrainNav, noteHref } from './nav';

interface Ref {
    path: string;
    title: string;
}

interface Props {
    start: { read: Ref[]; sources: Ref[] };
    tops: { path: string; label: string; hint: string; count: number }[];
    health: { broken: { from: string; title: string; to: string }[]; undistilled: Ref[] };
    counts: Record<string, number>;
}

const SCOPES = [
    ['books', 'Livres'],
    ['sources', 'Sources'],
    ['projects', 'Projets'],
    ['areas', 'Domaines'],
] as const;

export default function BrainHome({ start, tops, health, counts }: Props) {
    return (
        <AppLayout title={tr('Brain')} eyebrow={`${counts.all} notes`}>
            <BrainNav current="/brain" />
            <Section n={1} title={tr('Par où commencer')}>
                <div className="grid gap-3 md:grid-cols-2">
                    <Panel title={tr('Livres lus')}>
                        <RefList refs={start.read} empty={tr('Aucun livre lu noté.')} />
                    </Panel>
                    <Panel title={tr('Dernières sources')}>
                        <RefList refs={start.sources} empty={tr('Aucune source classée.')} />
                    </Panel>
                </div>
                <ul className="mt-3 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                    {tops.map((t) => (
                        <li key={t.path} className="rounded-xl border-2 border-ink bg-panel p-3 shadow-hard-sm">
                            <Link href="/brain/tree" className="font-head text-[17px] font-extrabold hover:underline">
                                {tr(t.label)}
                            </Link>
                            <p className="text-[13px] text-muted">{tr(t.hint)}</p>
                            <p className="mt-1 text-[12.5px] text-muted tabular-nums">
                                {t.count} {tr('notes')}
                            </p>
                        </li>
                    ))}
                </ul>
                <p className="mt-3 flex flex-wrap gap-2 text-[13px]">
                    {SCOPES.map(([k, label]) => (
                        <Link
                            key={k}
                            href={`/brain/search?scope=${k}&q=`}
                            className="rounded-full border border-ink px-3 py-1 hover:bg-sunk"
                        >
                            {tr(label)} · {counts[k] ?? 0}
                        </Link>
                    ))}
                </p>
            </Section>
            <Section n={2} title={tr('Santé du brain')}>
                <div className="grid gap-3 md:grid-cols-2">
                    <Panel title={`Liens cassés · ${health.broken.length}`}>
                        {health.broken.length === 0 ? (
                            <p className="text-[14px] text-muted">{tr('Aucun lien cassé.')}</p>
                        ) : (
                            <ul className="grid gap-1 text-[14px]">
                                {health.broken.slice(0, 12).map((b) => (
                                    <li key={`${b.from}>${b.to}`}>
                                        <Link href={noteHref(b.from)} className="font-medium hover:underline">
                                            {b.title}
                                        </Link>
                                        <span className="text-muted"> {tr("→ une note qui n'existe pas")}</span>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </Panel>
                    <Panel title={`À distiller · ${health.undistilled.length}`}>
                        <RefList refs={health.undistilled.slice(0, 12)} empty={tr('Tout est distillé.')} />
                    </Panel>
                </div>
            </Section>
        </AppLayout>
    );
}

function Panel({ title, children }: { title: string; children: React.ReactNode }) {
    return (
        <div className="rounded-xl border-2 border-ink bg-panel p-3.5 shadow-hard-sm">
            <h3 className="mb-2 font-head text-[16px] font-extrabold">{title}</h3>
            {children}
        </div>
    );
}

function RefList({ refs, empty }: { refs: Ref[]; empty: string }) {
    if (refs.length === 0) return <p className="text-[14px] text-muted">{empty}</p>;
    return (
        <ul className="grid gap-1 text-[14px]">
            {refs.map((r) => (
                <li key={r.path}>
                    <Link href={noteHref(r.path)} className="hover:underline">
                        {r.title}
                    </Link>
                </li>
            ))}
        </ul>
    );
}
