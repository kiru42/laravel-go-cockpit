import { router } from '@inertiajs/react';
import { dayTitle } from '@/lib/dates';
import { t as tr } from '@/lib/i18n';
import AppLayout, { Section } from '@/layouts/AppLayout';
import type { Routine } from '@/types/brain';

interface Group {
    part: string;
    label: string;
    routines: Routine[];
}

export default function RoutinesIndex({ today, groups, later }: { today: string; groups: Group[]; later: Routine[] }) {
    const due = groups.reduce((n, g) => n + g.routines.filter((r) => !r.doneToday).length, 0);
    const done = groups.reduce((n, g) => n + g.routines.filter((r) => r.doneToday).length, 0);

    return (
        <AppLayout title={tr('Routines')} eyebrow={dayTitle(today)}>
            <p className="mb-8 flex flex-wrap gap-x-5 gap-y-1 border-y border-line py-2 text-[13px] text-muted">
                <span>
                    <b className="text-ink tabular-nums">{due}</b> {tr("à faire aujourd'hui")}
                </span>
                <span>
                    <b className="text-ink tabular-nums">{done}</b> {tr('faites')}
                </span>
            </p>
            {groups.map((g, i) => (
                <Section key={g.part} n={i + 1} title={tr(g.label)} count={g.routines.length}>
                    {g.routines.length === 0 ? (
                        <p className="text-[14.5px] text-muted">{tr('Rien à ce moment de la journée.')}</p>
                    ) : (
                        <ul className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
                            {g.routines.map((r) => (
                                <RoutineTile key={r.id} routine={r} />
                            ))}
                        </ul>
                    )}
                </Section>
            ))}
            <Section n={groups.length + 1} title={tr("Pas aujourd'hui")} count={later.length}>
                <ul className="flex flex-wrap gap-2">
                    {later.map((r) => (
                        <li key={r.id} className="rounded-full border border-line px-3 py-1 text-[13px] text-muted">
                            {r.name} · {tr(r.cadence)}
                        </li>
                    ))}
                </ul>
            </Section>
        </AppLayout>
    );
}

function RoutineTile({ routine: r }: { routine: Routine }) {
    const toggle = () =>
        router.post('/checkins', { id: r.id, hash: r.hash, done: !r.doneToday }, { preserveScroll: true });

    return (
        <li
            className={`flex items-center gap-3 rounded-xl border-2 border-ink p-3.5 shadow-hard-sm ${
                r.doneToday ? 'bg-done' : 'bg-panel'
            }`}
        >
            <button
                type="button"
                aria-pressed={r.doneToday}
                aria-label={`${tr(r.doneToday ? 'Retirer la validation :' : 'Valider :')} ${r.name}`}
                className="flex size-10 shrink-0 items-center justify-center rounded-lg border-2 border-ink bg-panel text-[18px] font-bold"
                onClick={toggle}
            >
                {r.doneToday ? '✓' : ''}
            </button>
            <div className="min-w-0">
                <p className="truncate text-[15px] font-semibold" title={r.text}>
                    {r.name}
                </p>
                <p className="text-[12.5px] text-muted">
                    {tr(r.cadence)}
                    {r.progress && ` · ${r.progress.count}/${r.progress.target} ${tr('cette semaine')}`}
                    {r.estLabel && ` · ${r.estLabel}`}
                    {r.streak > 0 &&
                        ` · 🔥 ${r.streak} ${r.unit === 'j' ? tr('j') : r.unit === 'sem' ? tr('sem') : tr('fois')}`}
                    {r.grace && ` · ${tr('ne rate pas 2 fois')}`}
                </p>
            </div>
        </li>
    );
}
