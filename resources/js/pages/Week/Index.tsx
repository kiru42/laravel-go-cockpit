import { Link } from '@inertiajs/react';
import { t as tr } from '@/lib/i18n';
import LoadBar, { levelClass } from '@/components/LoadBar';
import AppLayout from '@/layouts/AppLayout';
import { dayNumber, dayShort, monthTitle } from '@/lib/dates';
import type { Load } from '@/types/brain';

interface Props {
    today: string;
    zoom: 'day' | '3days' | 'week' | 'month';
    start: string;
    prev: string;
    next: string;
    lead: number;
    days: Load[];
}

const ZOOMS = [
    { k: 'day', label: 'Jour' },
    { k: '3days', label: '3 jours' },
    { k: 'week', label: 'Semaine' },
    { k: 'month', label: 'Mois' },
] as const;

const PARTS = [
    ['morning', 'Matin'],
    ['afternoon', 'Après-midi'],
    ['evening', 'Soir'],
    ['anytime', 'Dans la journée'],
] as const;

export default function WeekIndex({ today, zoom, start, prev, next, lead, days }: Props) {
    const scale = Math.max(...days.map((d) => Math.max(d.cap, d.total)), 1) * 1.08;
    const title =
        zoom === 'month' ? monthTitle(start) : `${dayShort(days[0].day)} → ${dayShort(days[days.length - 1].day)}`;

    return (
        <AppLayout title={tr('Semaine')} eyebrow={title}>
            <div className="mb-6 flex flex-wrap items-center gap-2">
                <div
                    role="group"
                    aria-label={tr('Zoom')}
                    className="flex overflow-hidden rounded-lg border-2 border-ink"
                >
                    {ZOOMS.map((z) => (
                        <Link
                            key={z.k}
                            href={`/week?zoom=${z.k}&start=${start}`}
                            aria-current={zoom === z.k ? 'true' : undefined}
                            className={`flex min-h-10 items-center px-3 text-[13.5px] font-semibold ${
                                zoom === z.k ? 'bg-ink text-bg' : 'bg-panel'
                            }`}
                        >
                            {tr(z.label)}
                        </Link>
                    ))}
                </div>
                <Link
                    href={`/week?zoom=${zoom}&start=${prev}`}
                    className="flex min-h-10 items-center rounded-lg border-2 border-ink bg-panel px-3"
                    aria-label={tr('Avant')}
                >
                    ←
                </Link>
                <Link
                    href={`/week?zoom=${zoom}&start=${today}`}
                    className="flex min-h-10 items-center rounded-lg border-2 border-ink bg-panel px-3 text-[13.5px] font-semibold"
                >
                    {tr("Aujourd'hui")}
                </Link>
                <Link
                    href={`/week?zoom=${zoom}&start=${next}`}
                    className="flex min-h-10 items-center rounded-lg border-2 border-ink bg-panel px-3"
                    aria-label={tr('Après')}
                >
                    →
                </Link>
            </div>

            {zoom === 'month' ? (
                <Month days={days} lead={lead} today={today} scale={scale} />
            ) : (
                <div
                    className={`grid gap-3 ${zoom === 'week' ? 'md:grid-cols-7' : zoom === '3days' ? 'md:grid-cols-3' : ''}`}
                >
                    {days.map((d) => (
                        <Day key={d.day} load={d} today={today} scale={scale} />
                    ))}
                </div>
            )}
        </AppLayout>
    );
}

function Day({ load, today, scale }: { load: Load; today: string; scale: number }) {
    const items = load.items ?? [];
    const routines = load.routineItems ?? [];

    return (
        <section
            className={`rounded-xl border-2 border-ink p-2.5 shadow-hard-sm ${load.day === today ? 'bg-panel' : 'bg-bg'}`}
        >
            <h2 className="font-head text-[16px] font-extrabold first-letter:uppercase">{dayShort(load.day)}</h2>
            <LoadBar load={load} scale={scale} thin />
            <p className={`mt-1 text-[12px] ${levelClass(load.level)}`} title={tr(load.phrase)}>
                {load.figure}
                {load.level === 'over'
                    ? ` · ${tr('au-delà du temps libre')}`
                    : load.level === 'high'
                      ? ` · ${tr('presque plein')}`
                      : ''}
            </p>
            {PARTS.map(([part, label]) => {
                const rs = routines.filter((r) => r.part === part);
                if (part !== 'anytime' && rs.length === 0) return null;
                if (part === 'anytime' && rs.length === 0 && items.length === 0) return null;
                return (
                    <div key={part} className="mt-2">
                        <h3 className="text-[11.5px] font-semibold tracking-wide text-muted uppercase">{tr(label)}</h3>
                        <ul className="grid gap-1">
                            {part === 'anytime' &&
                                items.map((t) => (
                                    <li
                                        key={t.id}
                                        className="rounded-md border border-ink bg-panel px-2 py-1 text-[13px] leading-snug"
                                    >
                                        {t.text}
                                        {t.estLabel && <span className="text-muted"> · {t.estLabel}</span>}
                                    </li>
                                ))}
                            {rs.map((r) => (
                                <li
                                    key={r.id}
                                    className={`rounded-md border border-line px-2 py-1 text-[13px] ${r.doneToday && load.day === today ? 'bg-done' : ''}`}
                                >
                                    ↻ {r.name}
                                    {r.estLabel && <span className="text-muted"> · {r.estLabel}</span>}
                                </li>
                            ))}
                        </ul>
                    </div>
                );
            })}
        </section>
    );
}

function Month({ days, lead, today, scale }: { days: Load[]; lead: number; today: string; scale: number }) {
    return (
        <div className="grid grid-cols-7 gap-1.5">
            {['lun', 'mar', 'mer', 'jeu', 'ven', 'sam', 'dim'].map((d) => (
                <div key={d} className="text-center text-[12px] text-muted">
                    {d}
                </div>
            ))}
            {Array.from({ length: lead }, (_, i) => (
                <div key={`lead-${i}`} />
            ))}
            {days.map((d) => (
                <Link
                    key={d.day}
                    href={`/week?zoom=day&start=${d.day}`}
                    title={tr(d.phrase)}
                    className={`flex min-h-16 flex-col gap-1 rounded-lg border-2 p-1.5 ${d.day === today ? 'border-ink bg-panel' : 'border-line'}`}
                >
                    <span className={`text-[13px] ${d.day === today ? 'font-bold' : ''}`}>{dayNumber(d.day)}</span>
                    <LoadBar load={d} scale={scale} thin />
                    <span className={`text-[11px] tabular-nums ${levelClass(d.level)}`}>{d.figure}</span>
                </Link>
            ))}
        </div>
    );
}
