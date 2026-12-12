import { Link } from '@inertiajs/react';
import { t as tr } from '@/lib/i18n';
import AppLayout from '@/layouts/AppLayout';
import { BrainNav, noteHref } from './nav';

interface Folder {
    name: string;
    path: string;
    label: string;
    hint: string;
    count: number;
    notes: { path: string; title: string }[];
    folders: Folder[];
}

export default function BrainTree({ tree }: { tree: Folder }) {
    return (
        <AppLayout title={tr('Arborescence')} eyebrow={tr('Brain')}>
            <BrainNav current="/brain/tree" />
            <div className="rounded-xl border-2 border-ink bg-panel p-3.5 shadow-hard-sm">
                {tree.folders.map((f) => (
                    <Branch key={f.path} folder={f} depth={0} />
                ))}
                <Notes notes={tree.notes} />
            </div>
        </AppLayout>
    );
}

function Branch({ folder, depth }: { folder: Folder; depth: number }) {
    return (
        <details open={depth === 0} className="py-0.5">
            <summary className="flex min-h-10 cursor-pointer items-center gap-2 rounded-md px-1 hover:bg-sunk">
                <span className={depth === 0 ? 'font-head text-[17px] font-extrabold' : 'font-semibold'}>
                    {folder.label}
                </span>
                {folder.hint && <span className="text-[12.5px] text-muted">{folder.hint}</span>}
                <span className="ml-auto text-[12px] text-muted tabular-nums">{folder.count}</span>
            </summary>
            <div className="ml-3 border-l border-line pl-3">
                {folder.folders.map((f) => (
                    <Branch key={f.path} folder={f} depth={depth + 1} />
                ))}
                <Notes notes={folder.notes} />
            </div>
        </details>
    );
}

function Notes({ notes }: { notes: { path: string; title: string }[] }) {
    return (
        <ul>
            {notes.map((n) => (
                <li key={n.path}>
                    <Link
                        href={noteHref(n.path)}
                        className="flex min-h-9 items-center px-1 text-[14px] hover:underline"
                    >
                        {n.title}
                    </Link>
                </li>
            ))}
        </ul>
    );
}
