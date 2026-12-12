import { Head, Link, usePage } from '@inertiajs/react';
import { t as tr } from '@/lib/i18n';
import { useEffect, useState, type ReactNode } from 'react';
import { pending } from '@/lib/outbox';
import Toast from '@/components/Toast';

const NAV = [
    {
        href: '/today',
        label: "Aujourd'hui",
        short: 'Jour',
        icon: 'M12 3v2M12 19v2M3 12h2M19 12h2M7 7l1.5 1.5M15.5 15.5 17 17M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8z',
    },
    { href: '/week', label: 'Semaine', icon: 'M4 6h16v14H4zM4 10h16M9 3v4M15 3v4' },
    { href: '/', label: 'Todos', icon: 'M4 6h16M4 12h16M4 18h10' },
    { href: '/routines', label: 'Routines', icon: 'M4 12a8 8 0 1 0 3-6.2M4 4v4h4' },
    {
        href: '/brain',
        label: 'Brain',
        icon: 'M9 4a3 3 0 0 0-3 3 3 3 0 0 0-2 5 3 3 0 0 0 2 5 3 3 0 0 0 6 0V7a3 3 0 0 0-3-3zM15 4a3 3 0 0 1 3 3 3 3 0 0 1 2 5 3 3 0 0 1-2 5 3 3 0 0 1-6 0',
    },
    {
        href: '/goals',
        label: 'Objectifs',
        icon: 'M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18zM12 17a5 5 0 1 0 0-10 5 5 0 0 0 0 10zM12 13a1 1 0 1 0 0-2 1 1 0 0 0 0 2z',
    },
    {
        href: '/rewards',
        label: 'Récompenses',
        icon: 'M20 12v9H4v-9M2 7h20v5H2zM12 21V7M12 7H7.5a2.5 2.5 0 1 1 0-5C11 2 12 7 12 7zM12 7h4.5a2.5 2.5 0 1 0 0-5C13 2 12 7 12 7z',
    },
    { href: '/whatsapp', label: 'WhatsApp', icon: 'M4 20l1.5-4A8 8 0 1 1 8 19.5zM9 10h6M9 13h4' },
    { href: '/review', label: 'Revue', icon: 'M9 11l3 3 8-8M20 12v7H4V5h11' },
    { href: '/bookmarks', label: 'Favoris', icon: 'M6 3h12v18l-6-4-6 4z' },
    { href: '/lists', label: 'Listes', icon: 'M9 6h11M9 12h11M9 18h11M4 6h.01M4 12h.01M4 18h.01' },
    {
        href: '/settings',
        label: 'Réglages',
        icon: 'M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z',
    },
    { href: '/folders', label: 'Domaines et projets', short: 'Domaines', icon: 'M3 7h6l2 2h10v10H3z' },
];

// the phone's bottom bar keeps the five daily views; the others stay in the side menu
const MOBILE = ['/today', '/week', '/', '/routines', '/brain'];

interface Props {
    title: string;
    eyebrow?: string;
    children: ReactNode;
}

export default function AppLayout({ title, eyebrow, children }: Props) {
    const { url } = usePage();
    const [offline, setOffline] = useState(false);
    const [waiting, setWaiting] = useState(0);
    useEffect(() => {
        const sync = () => {
            setOffline(!navigator.onLine);
            setWaiting(pending(localStorage).length);
        };
        sync();
        for (const e of ['online', 'offline', 'outbox']) window.addEventListener(e, sync);
        return () => {
            for (const e of ['online', 'offline', 'outbox']) window.removeEventListener(e, sync);
        };
    }, []);
    const active = (href: string) => (href === '/' ? url === '/' : url.startsWith(href));

    return (
        <>
            <Head title={`${title} · Cockpit Go`} />
            <div className="min-h-screen font-sans md:flex">
                <aside className="hidden w-60 shrink-0 bg-side px-4 py-6 text-side-ink md:block">
                    <div className="mb-8 px-2 font-head text-xl font-extrabold">
                        Cockpit <span className="rounded bg-accent px-1.5 text-ink">Go</span>
                    </div>
                    <nav aria-label={tr('Navigation principale')} className="flex flex-col gap-1">
                        {NAV.map((item) => (
                            <Link
                                key={item.href}
                                href={item.href}
                                aria-current={active(item.href) ? 'page' : undefined}
                                className={`flex items-center gap-3 rounded-lg px-3 py-2.5 text-[14.5px] ${
                                    active(item.href)
                                        ? 'bg-accent font-semibold text-ink'
                                        : 'text-side-muted hover:bg-white/10 hover:text-side-ink'
                                }`}
                            >
                                <Icon d={item.icon} />
                                {tr(item.label)}
                            </Link>
                        ))}
                    </nav>
                    <p className="mt-10 px-2 text-[12px] leading-snug text-side-muted">
                        {tr(
                            "Version d'essai en Go : elle écrit dans sa propre copie du brain, jamais envoyée. Le vrai cockpit reste la référence.",
                        )}
                    </p>
                </aside>

                <main className="mx-auto w-full max-w-[1100px] px-4 pt-6 pb-28 md:px-10 md:pt-10 md:pb-16">
                    {(offline || waiting > 0) && (
                        <p
                            role="status"
                            className="mb-4 rounded-lg border-2 border-ink bg-sunk px-3 py-2 text-[13.5px]"
                        >
                            {offline && tr('Hors ligne : la page affichée est la dernière vue enregistrée.')}
                            {waiting > 0 && ` ${waiting} ${tr('cochée(s) hors ligne, en attente du réseau.')}`}
                        </p>
                    )}
                    {eyebrow && (
                        <p className="mb-1 text-[13px] font-medium text-muted first-letter:uppercase">{eyebrow}</p>
                    )}
                    <h1 className="mb-6 font-head text-[30px] leading-tight font-extrabold md:text-[40px]">{title}</h1>
                    {children}
                </main>
                <Toast />

                <nav
                    aria-label={tr('Navigation principale')}
                    className="fixed inset-x-0 bottom-0 flex border-t-2 border-ink bg-side text-side-ink md:hidden"
                >
                    {NAV.filter((item) => MOBILE.includes(item.href)).map((item) => (
                        <Link
                            key={item.href}
                            href={item.href}
                            aria-current={active(item.href) ? 'page' : undefined}
                            className={`flex min-h-14 flex-1 flex-col items-center justify-center gap-0.5 text-[11px] ${
                                active(item.href) ? 'font-semibold text-accent' : 'text-side-muted'
                            }`}
                        >
                            <Icon d={item.icon} />
                            {tr(item.short ?? item.label)}
                        </Link>
                    ))}
                </nav>
            </div>
        </>
    );
}

function Icon({ d }: { d: string }) {
    return (
        <svg
            width="20"
            height="20"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            aria-hidden="true"
        >
            <path d={d} strokeLinecap="round" strokeLinejoin="round" />
        </svg>
    );
}

export function Section({
    n,
    title,
    count,
    children,
}: {
    n: number;
    title: string;
    count?: number;
    children: ReactNode;
}) {
    return (
        <section className="mb-10">
            <h2 className="mb-3 flex items-baseline gap-3 font-head text-[22px] font-extrabold">
                <span className="text-[13px] font-bold text-muted tabular-nums">{String(n).padStart(2, '0')}</span>
                {title}
                {count !== undefined && <span className="font-sans text-[13px] font-medium text-muted">{count}</span>}
            </h2>
            {children}
        </section>
    );
}
