import AppLayout, { Section } from '@/layouts/AppLayout';
import { t as tr } from '@/lib/i18n';
import { dayTitle } from '@/lib/dates';

interface Goal {
    id: string;
    title: string;
    measure: string;
    deadline: string;
    proposed: boolean;
    paused: boolean;
    done: number;
    open: number;
    current: number;
    target: number;
    pct: number;
    state: '' | 'ok' | 'ahead' | 'behind';
    label: string;
}

const STATE = { ok: 'bg-done', ahead: 'bg-done', behind: 'bg-late', '': 'bg-panel' };

export default function GoalsIndex({ today, pillars }: { today: string; pillars: { name: string; goals: Goal[] }[] }) {
    return (
        <AppLayout title={tr('Objectifs')} eyebrow={dayTitle(today)}>
            {pillars.map((p, i) => (
                <Section key={p.name} n={i + 1} title={p.name} count={p.goals.length}>
                    <div className="overflow-x-auto rounded-xl border-2 border-ink bg-panel shadow-hard-sm">
                        <table className="w-full min-w-[640px] text-left text-[14px]">
                            <thead className="border-b-2 border-ink text-[12.5px] text-muted">
                                <tr>
                                    <th className="p-2.5">{tr('Objectif')}</th>
                                    <th className="p-2.5">{tr('Avancement')}</th>
                                    <th className="p-2.5">{tr('Échéance')}</th>
                                    <th className="p-2.5">{tr('Todos')}</th>
                                </tr>
                            </thead>
                            <tbody>
                                {p.goals.map((g) => (
                                    <tr key={g.id} className="border-b border-line last:border-0 align-top">
                                        <td className="p-2.5">
                                            <span className="mr-2 text-[12px] font-bold text-muted">{g.id}</span>
                                            <span className="font-semibold">{g.title}</span>
                                            {g.proposed && (
                                                <span className="ml-2 rounded-full border border-ink bg-accent px-2 text-[11.5px]">
                                                    {tr('proposé — à valider')}
                                                </span>
                                            )}
                                            {g.paused && (
                                                <span className="ml-2 rounded-full border border-line px-2 text-[11.5px] text-muted">
                                                    {tr('en pause')}
                                                </span>
                                            )}
                                            <p
                                                className="mt-0.5 line-clamp-2 text-[12.5px] text-muted"
                                                title={g.measure}
                                            >
                                                {g.measure}
                                            </p>
                                        </td>
                                        <td className="w-48 p-2.5">
                                            {g.target > 0 ? (
                                                <>
                                                    <div className="h-2.5 rounded-sm border-2 border-ink">
                                                        <div
                                                            className="h-full bg-accent-strong"
                                                            style={{ width: `${g.pct}%` }}
                                                        />
                                                    </div>
                                                    <p className="mt-1 text-[12.5px] tabular-nums">
                                                        {g.current}/{g.target}
                                                    </p>
                                                </>
                                            ) : (
                                                <p className="text-[12.5px] text-muted">
                                                    {tr('mesure à suivre ailleurs')}
                                                </p>
                                            )}
                                            {g.label && (
                                                <span
                                                    className={`mt-1 inline-block rounded-full border border-ink px-2 text-[11.5px] ${STATE[g.state]}`}
                                                >
                                                    {tr(g.label)}
                                                </span>
                                            )}
                                        </td>
                                        <td className="p-2.5 text-[13px]">{g.deadline}</td>
                                        <td className="p-2.5 text-[13px] tabular-nums">
                                            {g.open} ouvertes · {g.done} faites
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </Section>
            ))}
        </AppLayout>
    );
}
