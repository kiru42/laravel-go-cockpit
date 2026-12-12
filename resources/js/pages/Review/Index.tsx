import AppLayout, { Section } from '@/layouts/AppLayout';
import { t as tr } from '@/lib/i18n';

interface Stale {
    id: string;
    text: string;
    folderTitle: string;
    days: number;
}
interface Issue {
    id: string;
    text: string;
    folder: string;
    problem: string;
}

const box = 'rounded-xl border-2 border-ink bg-panel p-3 shadow-hard-sm';

export default function ReviewIndex({
    triage,
    issues,
}: {
    triage: { items: Stale[]; total: number };
    issues: Issue[];
}) {
    return (
        <AppLayout title={tr('Revue')} eyebrow={tr('Chaque semaine')}>
            <Section n={1} title={tr('À trier')} count={triage.total}>
                {triage.items.length === 0 ? (
                    <p className="text-[14.5px] text-muted">
                        {tr('Rien à trier : aucune todo oubliée depuis 30 jours.')}
                    </p>
                ) : (
                    <ul className={box}>
                        {triage.items.map((s) => (
                            <li key={s.id} className="border-b border-line py-1.5 last:border-0">
                                <div className="text-[14.5px]">{s.text}</div>
                                <div className="text-[12.5px] text-muted">
                                    {s.folderTitle} · {s.days} {tr('j sans changement')}
                                </div>
                            </li>
                        ))}
                        {triage.total > triage.items.length && (
                            <li className="pt-1.5 text-[12.5px] text-muted">
                                {triage.items.length} / {triage.total}
                            </li>
                        )}
                    </ul>
                )}
            </Section>
            <Section n={2} title={tr('Lignes du brain à corriger')} count={issues.length}>
                {issues.length === 0 ? (
                    <p className="text-[14.5px] text-muted">{tr('Tout est lisible.')}</p>
                ) : (
                    <>
                        <p className="mb-2 text-[13px] text-muted">
                            {tr('Valeurs écrites à la main que le cockpit ignore : corrige-les dans le fichier.')}
                        </p>
                        <ul className={box}>
                            {issues.map((i) => (
                                <li key={`${i.id}-${i.problem}`} className="border-b border-line py-1.5 last:border-0">
                                    <div className="text-[14.5px]">{i.text}</div>
                                    <div className="text-[12.5px] text-muted">
                                        {i.folder} · {tr(i.problem)}
                                    </div>
                                </li>
                            ))}
                        </ul>
                    </>
                )}
            </Section>
        </AppLayout>
    );
}
