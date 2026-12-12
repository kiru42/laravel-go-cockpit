import { Link } from '@inertiajs/react';
import { t as tr } from '@/lib/i18n';
import AppLayout, { Section } from '@/layouts/AppLayout';
import type { Folder } from '@/types/brain';

interface Props {
    areas: Folder[];
    projects: Folder[];
}

const STATUS: Record<string, string> = {
    active: 'actif',
    paused: 'en pause',
    done: 'terminé',
    someday: 'un jour',
};

export default function FoldersIndex({ areas, projects }: Props) {
    return (
        <AppLayout title={tr('Domaines et projets')}>
            <Section n={1} title={tr('Projets')} count={projects.length}>
                <FolderList folders={projects} />
            </Section>
            <Section n={2} title={tr('Domaines')} count={areas.length}>
                <FolderList folders={areas} />
            </Section>
        </AppLayout>
    );
}

function FolderList({ folders }: { folders: Folder[] }) {
    return (
        <ul className="overflow-hidden rounded-xl border-2 border-ink bg-panel shadow-hard-sm">
            {folders.map((f) => (
                <li key={f.path} className="border-b border-line last:border-b-0">
                    <Link
                        href={`/notes?path=${encodeURIComponent(`${f.path}/About.md`)}`}
                        className="flex min-h-12 items-center gap-3 px-4 py-2.5 hover:bg-sunk"
                    >
                        <span className="min-w-0 flex-1">
                            <span className="block truncate text-[15px] font-semibold">{f.title}</span>
                            {f.summary && <span className="block truncate text-[13px] text-muted">{f.summary}</span>}
                        </span>
                        {f.status && f.status !== 'active' && (
                            <span className="shrink-0 rounded-full border border-ink bg-sunk px-2 py-0.5 text-[12px]">
                                {tr(STATUS[f.status] ?? f.status)}
                            </span>
                        )}
                        <span className="w-20 shrink-0 text-right text-[13px] text-muted tabular-nums">
                            {f.open > 0 ? `${f.open} todo${f.open > 1 ? 's' : ''}` : '—'}
                        </span>
                    </Link>
                </li>
            ))}
        </ul>
    );
}
