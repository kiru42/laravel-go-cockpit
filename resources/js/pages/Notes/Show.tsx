import { router } from '@inertiajs/react';
import type { MouseEvent } from 'react';
import AppLayout from '@/layouts/AppLayout';

interface Props {
    path: string;
    title: string;
    html: string;
    crumbs: { label: string }[];
}

export default function NotesShow({ title, html, crumbs }: Props) {
    // In-app note links go through Inertia so the page is not reloaded...
    const follow = (e: MouseEvent<HTMLDivElement>) => {
        const a = (e.target as HTMLElement).closest('a');
        const href = a?.getAttribute('href');
        if (href?.startsWith('/notes?')) {
            e.preventDefault();
            router.visit(href);
        }
    };

    return (
        <AppLayout title={title} eyebrow={crumbs.map((c) => c.label).join(' › ')}>
            <article className="max-w-[72ch] rounded-xl border-2 border-ink bg-panel px-5 py-6 shadow-hard-sm md:px-8">
                {/* The HTML comes from the Go renderer, which drops raw HTML from the notes. */}
                <div className="prose-note" onClick={follow} dangerouslySetInnerHTML={{ __html: html }} />
            </article>
        </AppLayout>
    );
}
