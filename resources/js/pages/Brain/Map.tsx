import { Link, router } from '@inertiajs/react';
import { t as tr } from '@/lib/i18n';
import { useState } from 'react';
import AppLayout from '@/layouts/AppLayout';
import { BrainNav, noteHref } from './nav';

interface Node {
    path: string;
    title: string;
    kind: string;
    private: boolean;
    links: number;
    x: number;
    y: number;
    r: number;
}

interface Props {
    map: { width: number; height: number; nodes: Node[]; edges: [number, number][] };
    hidePrivate: boolean;
    canShow: boolean;
}

// one colour per top folder, as the legend says
const KIND: Record<string, [string, string]> = {
    projects: ['var(--color-late-ink)', 'Projets'],
    areas: ['var(--color-accent-strong)', 'Domaines'],
    resources: ['#3a6ea5', 'Ressources'],
    archives: ['var(--color-muted)', 'Archives'],
    root: ['var(--color-ink)', 'Racine'],
};

export default function BrainMap({ map, hidePrivate, canShow }: Props) {
    const [hover, setHover] = useState<Node | null>(null);

    return (
        <AppLayout title={tr('Carte du brain')} eyebrow={`${map.nodes.length} notes · ${map.edges.length} liens`}>
            <BrainNav current="/brain/map" />
            <div className="mb-3 flex flex-wrap items-center gap-3 text-[13px]">
                {Object.entries(KIND).map(([k, [color, label]]) => (
                    <span key={k} className="flex items-center gap-1.5">
                        <span className="size-3 rounded-full" style={{ background: color }} />
                        {tr(label)}
                    </span>
                ))}
                {canShow && (
                    <label className="ml-auto flex min-h-10 items-center gap-2 font-medium">
                        <input
                            type="checkbox"
                            checked={hidePrivate}
                            onChange={(e) =>
                                router.get('/brain/map', e.target.checked ? { private: 'hide' } : {}, {
                                    preserveScroll: true,
                                })
                            }
                        />
                        {tr('Masquer le privé')}
                    </label>
                )}
            </div>
            <p className="mb-2 min-h-6 text-[14px]" aria-live="polite">
                {hover ? (
                    <Link href={noteHref(hover.path)} className="font-semibold underline">
                        {hover.title} · {hover.links} lien{hover.links > 1 ? 's' : ''}
                    </Link>
                ) : (
                    <span className="text-muted">{tr('Survole ou touche un point pour voir la note.')}</span>
                )}
            </p>
            <div className="overflow-auto rounded-xl border-2 border-ink bg-panel shadow-hard-sm">
                <svg
                    viewBox={`0 0 ${map.width} ${map.height}`}
                    className="h-auto w-full min-w-[640px]"
                    role="img"
                    aria-label={tr('Carte des notes et de leurs liens')}
                >
                    <g stroke="var(--color-line)" strokeWidth="1">
                        {map.edges.map(([a, b]) => (
                            <line
                                key={`${a}-${b}`}
                                x1={map.nodes[a].x}
                                y1={map.nodes[a].y}
                                x2={map.nodes[b].x}
                                y2={map.nodes[b].y}
                            />
                        ))}
                    </g>
                    {map.nodes.map((n) => (
                        <a
                            key={n.path}
                            href={noteHref(n.path)}
                            onMouseEnter={() => setHover(n)}
                            onFocus={() => setHover(n)}
                        >
                            <title>{n.title}</title>
                            <circle
                                cx={n.x}
                                cy={n.y}
                                r={n.r + 1}
                                fill={(KIND[n.kind] ?? KIND.root)[0]}
                                stroke="var(--color-ink)"
                                strokeWidth={n.private ? 2 : 0.5}
                            />
                        </a>
                    ))}
                </svg>
            </div>
        </AppLayout>
    );
}
