import { Link } from '@inertiajs/react';
import { t as tr } from '@/lib/i18n';
import LoadBar, { levelClass } from '@/components/LoadBar';
import TodoCard from '@/components/TodoCard';
import AppLayout, { Section } from '@/layouts/AppLayout';
import { dayTitle, weekday } from '@/lib/dates';
import type { Load, Move, Todo } from '@/types/brain';

interface Props {
    today: string;
    load: Load;
    week: Load[];
    dueNow: Todo[];
    focus: Todo[];
    next: { todo: Todo; why: string[] } | null;
    moves: Move[];
}

export default function TodayIndex({ today, load, week, dueNow, focus, next, moves }: Props) {
    const scale = Math.max(...week.map((d) => Math.max(d.cap, d.total)), 1) * 1.08;

    return (
        <AppLayout title={tr("Aujourd'hui")} eyebrow={dayTitle(today)}>
            <div className="mb-8 rounded-xl border-2 border-ink bg-panel p-3.5 shadow-hard-sm">
                <LoadBar load={load} />
                <p className={`mt-2 text-[13.5px] ${levelClass(load.level)}`}>{tr(load.phrase)}</p>
                {load.noEst > 0 && (
                    <p className="text-[12.5px] text-muted">
                        {load.noEst} todo{load.noEst > 1 ? 's' : ''}{' '}
                        {tr('sans durée : la charge est au moins celle-ci.')}
                    </p>
                )}
            </div>

            <Section n={1} title={tr('Prochaine tâche')}>
                {next ? (
                    <div className="max-w-xl">
                        <ul>
                            <TodoCard todo={next.todo} tone="today" moves={moves} today={today} />
                        </ul>
                        {next.why.length > 0 && (
                            <p className="mt-2 text-[13px] text-muted">
                                {tr('Pourquoi :')} {next.why.map(tr).join(', ')}.
                            </p>
                        )}
                    </div>
                ) : (
                    <p className="text-[14.5px] text-muted">{tr('Rien à faire : profite.')}</p>
                )}
            </Section>

            {focus.length > 0 && (
                <Section n={2} title={tr('En cours')} count={focus.length}>
                    <ul className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
                        {focus.map((t) => (
                            <TodoCard key={t.id} todo={t} tone="today" moves={moves} today={today} />
                        ))}
                    </ul>
                </Section>
            )}

            <Section n={focus.length > 0 ? 3 : 2} title={tr("À faire aujourd'hui")} count={dueNow.length}>
                {dueNow.length === 0 ? (
                    <p className="text-[14.5px] text-muted">{tr('Rien de prévu ni en retard.')}</p>
                ) : (
                    <ul className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
                        {dueNow.map((t) => (
                            <TodoCard
                                key={t.id}
                                todo={t}
                                tone={t.due && t.due < today ? 'late' : 'today'}
                                moves={moves}
                                today={today}
                            />
                        ))}
                    </ul>
                )}
            </Section>

            <Section n={focus.length > 0 ? 4 : 3} title={tr('7 jours')}>
                <ul className="grid grid-cols-7 gap-2">
                    {week.map((d) => (
                        <li key={d.day}>
                            <Link
                                href={`/week?zoom=day&start=${d.day}`}
                                className="flex min-h-10 flex-col gap-1 rounded-lg p-1 hover:bg-sunk"
                                title={tr(d.phrase)}
                            >
                                <span
                                    className={`text-[12px] tabular-nums ${d.day === today ? 'font-bold' : ''} ${levelClass(d.level)}`}
                                >
                                    {d.figure.split(' / ')[0]}
                                </span>
                                <LoadBar load={d} scale={scale} thin />
                                <span className={`text-[12px] ${d.day === today ? 'font-bold' : 'text-muted'}`}>
                                    {weekday(d.day)}
                                </span>
                            </Link>
                        </li>
                    ))}
                </ul>
            </Section>
        </AppLayout>
    );
}
