import { router } from '@inertiajs/react';
import AppLayout, { Section } from '@/layouts/AppLayout';
import { t as tr } from '@/lib/i18n';
import type { List } from '@/types/brain';

interface Props {
    wallet: {
        balance: number;
        karma: number;
        today: number;
        last30: number;
        recent: { date: string; kind: string; text: string; pts: number }[];
    };
    lists: List[];
    tiers: { text: string; karma: number; horizon: string; list: string; unlocked: boolean }[];
}

const pts = (n: number) => `${n.toLocaleString('fr-FR')} pts`;

export default function RewardsIndex({ wallet, lists, tiers }: Props) {
    return (
        <AppLayout title={tr('Récompenses')} eyebrow={tr('Points')}>
            <p className="mb-8 flex flex-wrap gap-x-5 gap-y-1 border-y border-line py-2 text-[13px] text-muted">
                <span>
                    <b className="text-ink tabular-nums">{pts(wallet.balance)}</b> {tr('à dépenser')}
                </span>
                <span>
                    <b className="text-ink tabular-nums">{pts(wallet.karma)}</b> {tr('de Karma')}
                </span>
                <span>
                    <b className="text-ink tabular-nums">+{wallet.today}</b> {tr("aujourd'hui")}
                </span>
                <span>
                    <b className="text-ink tabular-nums">{pts(wallet.last30)}</b> {tr('sur 30 jours')}
                </span>
            </p>
            <Section n={1} title={tr('Paliers de Karma')} count={tiers.length}>
                {tiers.length === 0 ? (
                    <p className="text-[14.5px] text-muted">{tr('Aucun palier.')}</p>
                ) : (
                    <ul className="grid gap-2">
                        {tiers.map((t) => {
                            const pct = Math.min(100, Math.round((wallet.karma / t.karma) * 100));
                            return (
                                <li
                                    key={`${t.list}-${t.text}`}
                                    className="rounded-xl border-2 border-ink bg-panel p-3 shadow-hard-sm"
                                >
                                    <div className="flex flex-wrap justify-between gap-2">
                                        <span className="font-semibold">{t.text}</span>
                                        <span className="text-[13px] text-muted tabular-nums">
                                            {t.unlocked ? 'débloqué' : `${pts(wallet.karma)} / ${pts(t.karma)}`}
                                        </span>
                                    </div>
                                    <div className="mt-2 h-2.5 rounded-sm border-2 border-ink">
                                        <div
                                            className="h-full bg-accent-strong"
                                            style={{ width: `${t.unlocked ? 100 : pct}%` }}
                                        />
                                    </div>
                                </li>
                            );
                        })}
                    </ul>
                )}
            </Section>
            {lists.map((l, i) => (
                <Section key={l.file} n={i + 2} title={`À échanger · ${l.name}`} count={l.items.length}>
                    <ul className="grid gap-2 md:grid-cols-2">
                        {l.items.map((it) => (
                            <li
                                key={it.n}
                                className="flex items-center justify-between gap-3 rounded-xl border-2 border-ink bg-panel p-3 shadow-hard-sm"
                            >
                                <span className="flex-1">{it.text}</span>
                                <span
                                    className={`shrink-0 rounded-full border border-ink px-2 text-[12.5px] tabular-nums ${it.price != null && it.price <= wallet.balance ? 'bg-done' : ''}`}
                                >
                                    {it.price != null ? pts(it.price) : tr('Prix à fixer')}
                                </span>
                                <button
                                    type="button"
                                    disabled={it.price == null || it.price > wallet.balance}
                                    aria-label={`${tr('Échanger :')} ${it.text}`}
                                    className="min-h-10 shrink-0 rounded-lg border-2 border-ink bg-accent px-3 text-[13px] font-semibold disabled:opacity-30"
                                    onClick={() =>
                                        router.post(
                                            '/rewards/redemptions',
                                            { file: l.file, n: it.n, item: it.text },
                                            { preserveScroll: true },
                                        )
                                    }
                                >
                                    {tr('Échanger')}
                                </button>
                            </li>
                        ))}
                    </ul>
                </Section>
            ))}
        </AppLayout>
    );
}
