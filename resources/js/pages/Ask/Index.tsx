import { Form, Link, usePage } from '@inertiajs/react';
import { t as tr } from '@/lib/i18n';
import type { ReactNode } from 'react';
import AppLayout from '@/layouts/AppLayout';
import { BrainNav, noteHref } from '../Brain/nav';

interface Source {
    n: number;
    path: string;
    title: string;
    heading: string;
}

interface Answered {
    question: string;
    answer: { text: string; sources: Source[]; model: string; costUsd: number; found: boolean };
}

interface Props {
    configured: boolean;
    capUsd: number;
    spentUsd: number;
    perHour: number;
}

const usd = (n: number) => `${n.toLocaleString('fr-FR', { maximumSignificantDigits: 2 })} $`;

// the answer's text with each [n] as a link to the page it cites
function withCites(text: string, sources: Source[]): ReactNode[] {
    const byN = new Map(sources.map((s) => [s.n, s]));
    return text.split(/(\[\d{1,2}\])/).map((part, i) => {
        const m = /^\[(\d{1,2})\]$/.exec(part);
        const s = m && byN.get(Number(m[1]));
        return s ? (
            <Link
                key={i}
                href={noteHref(s.path)}
                title={s.title}
                aria-label={`Source ${s.n} : ${s.title}`}
                className="mx-0.5 rounded bg-accent px-1 text-[12px] font-bold"
            >
                {s.n}
            </Link>
        ) : (
            <span key={i}>{part}</span>
        );
    });
}

export default function AskIndex({ configured, capUsd, spentUsd, perHour }: Props) {
    const flash = usePage().flash as { answer?: Answered };
    const a = flash.answer;

    return (
        <AppLayout title={tr('Demander au brain')} eyebrow={tr('Brain')}>
            <BrainNav current="" />
            {!configured && (
                <p role="status" className="mb-4 rounded-xl border-2 border-ink bg-sunk p-3 text-[14.5px]">
                    {tr("Pas branché sur cette instance : aucun moteur n'est configuré, aucune question ne part.")}
                </p>
            )}
            <Form action="/ask" method="post" options={{ preserveScroll: true }} className="mb-2 flex gap-2">
                {({ processing }) => (
                    <>
                        <input
                            name="question"
                            maxLength={500}
                            required
                            defaultValue={a?.question}
                            placeholder={tr('Pose une question à tes notes…')}
                            aria-label={tr('Ta question au brain')}
                            className="min-h-10 w-full rounded-lg border-2 border-ink bg-panel px-3 text-[14.5px]"
                        />
                        <button
                            type="submit"
                            disabled={processing || !configured}
                            className="min-h-10 rounded-lg border-2 border-ink bg-accent px-4 font-semibold disabled:opacity-50"
                        >
                            {processing ? tr('Je cherche…') : tr('Demander')}
                        </button>
                    </>
                )}
            </Form>
            <p className="mb-6 text-[13px] text-muted">
                {tr('La réponse vient seulement de tes pages, chacune citée.')} {tr('Au plus')} {perHour}{' '}
                {tr('questions par heure · ce mois-ci :')} {usd(spentUsd)} {tr('sur')} {usd(capUsd)}.
            </p>
            {a && (
                <section
                    aria-label={tr('Réponse')}
                    className="rounded-xl border-2 border-ink bg-panel p-4 shadow-hard-sm"
                >
                    <p className="text-[15px] leading-relaxed whitespace-pre-line">
                        {withCites(a.answer.text, a.answer.sources)}
                    </p>
                    {a.answer.sources.length > 0 && (
                        <>
                            <h3 className="mt-4 font-head text-[16px] font-extrabold">{tr('Pages citées')}</h3>
                            <ol className="mt-1 grid gap-1 text-[14px]">
                                {a.answer.sources.map((s) => (
                                    <li key={`${s.n}-${s.heading}`} value={s.n}>
                                        {s.n}.{' '}
                                        <Link href={noteHref(s.path)} className="underline">
                                            {s.title}
                                        </Link>
                                        {s.heading && <span className="text-muted"> › {s.heading}</span>}
                                    </li>
                                ))}
                            </ol>
                        </>
                    )}
                    {a.answer.model && (
                        <p className="mt-3 text-[12.5px] text-muted">
                            {tr('Répondu par')} {a.answer.model} · ≈ {usd(a.answer.costUsd)}
                        </p>
                    )}
                </section>
            )}
        </AppLayout>
    );
}
