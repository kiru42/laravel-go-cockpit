import { Form, Link } from '@inertiajs/react';
import { t as tr } from '@/lib/i18n';

export const noteHref = (path: string) => `/notes?path=${encodeURIComponent(path)}`;

const TABS = [
    { href: '/brain', label: 'Accueil' },
    { href: '/brain/tree', label: 'Arborescence' },
    { href: '/brain/map', label: 'Carte' },
    { href: '/ask', label: 'Demander' },
];

export function BrainNav({ current, q = '' }: { current: string; q?: string }) {
    return (
        <div className="mb-6 flex flex-wrap items-center gap-2">
            <nav aria-label={tr('Brain')} className="flex overflow-hidden rounded-lg border-2 border-ink">
                {TABS.map((t) => (
                    <Link
                        key={t.href}
                        href={t.href}
                        aria-current={current === t.href ? 'page' : undefined}
                        className={`flex min-h-10 items-center px-3 text-[13.5px] font-semibold ${
                            current === t.href ? 'bg-ink text-bg' : 'bg-panel'
                        }`}
                    >
                        {tr(t.label)}
                    </Link>
                ))}
            </nav>
            <Form action="/brain/search" method="get" className="flex min-w-60 flex-1 gap-2">
                <input
                    type="search"
                    name="q"
                    defaultValue={q}
                    placeholder={tr('Chercher une note…')}
                    aria-label={tr('Chercher dans le brain')}
                    className="min-h-10 w-full rounded-lg border-2 border-ink bg-panel px-3 text-[14.5px]"
                />
            </Form>
        </div>
    );
}
