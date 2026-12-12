import { Form, Link, router } from '@inertiajs/react';
import AppLayout, { Section } from '@/layouts/AppLayout';
import { t as tr } from '@/lib/i18n';

interface Chat {
    jid: string;
    name: string;
    last: string;
    at: string;
}
interface Message {
    id: string;
    text: string;
    fromMe: boolean;
    at: string;
}
interface Props {
    status: { state: 'disabled' | 'offline' | 'connected'; label: string };
    autoReply: boolean;
    canDraft: boolean;
    chats: Chat[];
    chat: string;
    messages: Message[];
    draft: string;
}

const box = 'rounded-xl border-2 border-ink bg-panel p-3 shadow-hard-sm';
const button = 'min-h-10 rounded-lg border-2 border-ink px-3 text-[14px] font-semibold disabled:opacity-30';
const time = (iso: string) =>
    new Date(iso).toLocaleString('fr-FR', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });

export default function WhatsAppIndex({ status, autoReply, canDraft, chats, chat, messages, draft }: Props) {
    const current = chats.find((c) => c.jid === chat);
    return (
        <AppLayout title="WhatsApp" eyebrow={tr('Messages')}>
            <p className="mb-6 flex flex-wrap gap-x-5 gap-y-1 border-y border-line py-2 text-[13px] text-muted">
                <span>
                    <b className="text-ink">{tr(status.label)}</b>
                </span>
                <span>{tr(autoReply ? 'Réponse automatique : allumée' : 'Réponse automatique : éteinte')}</span>
                <span>{tr('Un message ne part que sur ton clic.')}</span>
            </p>
            {status.state === 'disabled' ? (
                <p className={`${box} text-[14.5px]`}>
                    {tr(
                        "Le connecteur est éteint sur cette instance : aucun appareil n'est lié et aucun message n'est lu.",
                    )}
                </p>
            ) : (
                <div className="grid gap-6 md:grid-cols-[minmax(0,1fr)_minmax(0,2fr)]">
                    <Section n={1} title={tr('Conversations')} count={chats.length}>
                        <ul className={box}>
                            {chats.length === 0 && <li className="text-[14px] text-muted">{tr('Aucun message.')}</li>}
                            {chats.map((c) => (
                                <li key={c.jid} className="border-b border-line py-1.5 last:border-0">
                                    <Link
                                        href={`/whatsapp?chat=${encodeURIComponent(c.jid)}`}
                                        className={`block ${c.jid === chat ? 'font-semibold' : ''}`}
                                    >
                                        <div className="text-[14.5px]">{c.name}</div>
                                        <div className="truncate text-[12.5px] text-muted">{c.last}</div>
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    </Section>
                    {current && (
                        <Section n={2} title={current.name} count={messages.length}>
                            <ul className={`${box} grid gap-2`}>
                                {messages.map((m) => (
                                    <li
                                        key={m.id}
                                        className={`max-w-[85%] rounded-lg border border-ink px-3 py-1.5 text-[14.5px] ${m.fromMe ? 'justify-self-end bg-done' : 'justify-self-start'}`}
                                    >
                                        <div>{m.text}</div>
                                        <div className="text-[11.5px] text-muted">{time(m.at)}</div>
                                    </li>
                                ))}
                            </ul>
                            <Form
                                key={`${chat}-${draft}`}
                                action="/whatsapp/messages"
                                method="post"
                                options={{ preserveScroll: true }}
                                transform={(data) => ({ ...data, chat })}
                                className="mt-3 grid gap-2"
                            >
                                <textarea
                                    name="text"
                                    required
                                    maxLength={4000}
                                    rows={3}
                                    defaultValue={draft}
                                    aria-label={tr('Brouillon')}
                                    placeholder={tr('Écris ta réponse…')}
                                    className="w-full rounded-lg border-2 border-ink bg-panel px-3 py-2 text-[14.5px]"
                                />
                                <div className="flex flex-wrap gap-2">
                                    <button
                                        type="button"
                                        disabled={!canDraft}
                                        title={canDraft ? undefined : tr('Demander au brain n’est pas branché ici.')}
                                        className={`${button} bg-panel`}
                                        onClick={() =>
                                            router.post(
                                                '/whatsapp/drafts/suggestions',
                                                { chat },
                                                { preserveScroll: true },
                                            )
                                        }
                                    >
                                        {tr('Proposer un brouillon')}
                                    </button>
                                    <button
                                        type="button"
                                        className={`${button} bg-panel`}
                                        onClick={(e) => {
                                            const text = e.currentTarget.form?.querySelector('textarea')?.value ?? '';
                                            router.post('/whatsapp/drafts', { chat, text }, { preserveScroll: true });
                                        }}
                                    >
                                        {tr('Garder le brouillon')}
                                    </button>
                                    <button
                                        type="submit"
                                        disabled={status.state !== 'connected'}
                                        className={`${button} bg-accent`}
                                    >
                                        {tr('Envoyer')}
                                    </button>
                                </div>
                            </Form>
                        </Section>
                    )}
                </div>
            )}
        </AppLayout>
    );
}
