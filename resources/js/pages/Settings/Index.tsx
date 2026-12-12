import { router } from '@inertiajs/react';
import { t as tr } from '@/lib/i18n';
import { useEffect, useState } from 'react';
import { currentLang } from '@/lib/i18n';
import { PALETTES } from '@/lib/palettes';
import { readTheme, saveTheme, type ThemeChoice } from '@/lib/theme';
import AppLayout, { Section } from '@/layouts/AppLayout';

interface Props {
    vapidKey: string;
    subscriptions: number;
    calendar: string;
}

const button = 'min-h-10 rounded-lg border-2 border-ink px-4 font-semibold disabled:opacity-50';

function keyBytes(base64: string) {
    const pad = '='.repeat((4 - (base64.length % 4)) % 4);
    const raw = atob((base64 + pad).replace(/-/g, '+').replace(/_/g, '/'));
    return Uint8Array.from(raw, (c) => c.charCodeAt(0));
}

async function registration() {
    return navigator.serviceWorker.register('/sw.js');
}

export default function SettingsIndex({ vapidKey, subscriptions, calendar }: Props) {
    const supported = typeof window !== 'undefined' && 'serviceWorker' in navigator && 'PushManager' in window;
    const [endpoint, setEndpoint] = useState<string | null>(null);
    const [error, setError] = useState('');
    const [theme, setTheme] = useState<ThemeChoice>(() => readTheme());
    const choose = (c: Partial<ThemeChoice>) => {
        const next = { ...theme, ...c };
        setTheme(next);
        saveTheme(next);
    };

    useEffect(() => {
        if (!supported) return;
        void registration()
            .then((r) => r.pushManager.getSubscription())
            .then((s) => setEndpoint(s?.endpoint ?? null));
    }, [supported, subscriptions]);

    async function turnOn() {
        setError('');
        try {
            if ((await Notification.requestPermission()) !== 'granted') {
                setError(tr('Les notifications sont refusées dans le navigateur : autorise-les dans ses réglages.'));
                return;
            }
            const r = await registration();
            const s = await r.pushManager.subscribe({
                userVisibleOnly: true,
                applicationServerKey: keyBytes(vapidKey),
            });
            const json = s.toJSON();
            router.post('/push/subscriptions', {
                endpoint: s.endpoint,
                p256dh: json.keys?.p256dh ?? '',
                auth: json.keys?.auth ?? '',
            });
        } catch {
            setError(tr("L'abonnement n'a pas pu se faire sur cet appareil."));
        }
    }

    async function turnOff() {
        const r = await registration();
        const s = await r.pushManager.getSubscription();
        if (!s) return;
        const at = s.endpoint;
        await s.unsubscribe();
        router.delete('/push/subscriptions', { data: { endpoint: at } });
    }

    return (
        <AppLayout title={tr('Réglages')} eyebrow={tr('Cockpit Go')}>
            <Section n={1} title={tr('Notifications')}>
                <div className="grid max-w-xl gap-3 rounded-xl border-2 border-ink bg-panel p-4 shadow-hard-sm">
                    <p className="text-[14.5px]">
                        {tr(
                            'Le récap du soir part à 21h (heure de Paris) : ce qui est fait, les routines qui restent, « Humeur ? ».',
                        )}
                    </p>
                    <p className="text-[13px] text-muted">
                        {subscriptions === 0
                            ? tr('Aucun appareil abonné.')
                            : `${subscriptions} ${tr('appareil(s) abonné(s).')}`}
                        {endpoint ? ' Cet appareil reçoit les notifications.' : ''}
                    </p>
                    {!supported ? (
                        <p className="text-[14px]">
                            {tr(
                                "Ce navigateur ne gère pas les notifications (sur iPhone : ajoute d'abord l'app à l'écran d'accueil).",
                            )}
                        </p>
                    ) : (
                        <div className="flex flex-wrap gap-2">
                            {endpoint ? (
                                <button type="button" className={`${button} bg-panel`} onClick={() => void turnOff()}>
                                    {tr('Désactiver sur cet appareil')}
                                </button>
                            ) : (
                                <button type="button" className={`${button} bg-accent`} onClick={() => void turnOn()}>
                                    {tr('Activer sur cet appareil')}
                                </button>
                            )}
                            <button
                                type="button"
                                disabled={subscriptions === 0}
                                className={`${button} bg-panel`}
                                onClick={() => router.post('/push/test')}
                            >
                                {tr('Envoyer un test')}
                            </button>
                        </div>
                    )}
                    {error && (
                        <p role="alert" className="text-[14px] text-late-ink">
                            {error}
                        </p>
                    )}
                </div>
            </Section>
            <Section n={2} title={tr('Agenda')}>
                <p className="max-w-xl rounded-xl border-2 border-ink bg-panel p-4 text-[14.5px] shadow-hard-sm">
                    {calendar
                        ? tr('Agenda branché : ses événements comptent dans la charge, en lecture seule.')
                        : tr(
                              "Agenda Google non branché sur cette instance : la charge ne compte pas l'agenda. Rien n'est jamais écrit dans ton agenda.",
                          )}
                </p>
            </Section>
            <Section n={3} title={tr('Langue')}>
                <div
                    role="group"
                    aria-label={tr('Langue')}
                    className="flex w-fit overflow-hidden rounded-lg border-2 border-ink"
                >
                    {(['fr', 'en'] as const).map((l) => (
                        <button
                            key={l}
                            type="button"
                            aria-pressed={currentLang() === l}
                            className={`min-h-10 px-4 font-semibold ${currentLang() === l ? 'bg-ink text-bg' : 'bg-panel'}`}
                            onClick={() => router.post('/settings/language', { lang: l })}
                        >
                            {l === 'fr' ? 'Français' : 'English'}
                        </button>
                    ))}
                </div>
            </Section>
            <Section n={4} title={tr('Palette')}>
                <label className="mb-3 flex min-h-10 items-center gap-2 font-medium">
                    <input
                        type="checkbox"
                        checked={theme.follow}
                        onChange={(e) => choose({ follow: e.target.checked })}
                    />
                    {tr('Suivre le système')}
                </label>
                {[false, true].map((dark) => (
                    <div key={String(dark)} className="mb-4">
                        <h3 className="mb-2 font-head text-[16px] font-extrabold">{tr(dark ? 'Sombre' : 'Clair')}</h3>
                        <ul className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
                            {PALETTES.filter((p) => p.dark === dark).map((p) => {
                                const picked = dark && theme.follow ? theme.night === p.id : theme.palette === p.id;
                                return (
                                    <li key={p.id}>
                                        <button
                                            type="button"
                                            aria-pressed={picked}
                                            onClick={() =>
                                                choose(dark && theme.follow ? { night: p.id } : { palette: p.id })
                                            }
                                            className={`flex min-h-12 w-full items-center gap-3 rounded-xl border-2 p-2 text-left ${
                                                picked ? 'border-ink shadow-hard-sm' : 'border-line'
                                            }`}
                                        >
                                            <span
                                                className="flex size-8 shrink-0 items-center justify-center rounded-md border border-ink"
                                                style={{ background: p.tokens.bg }}
                                            >
                                                <span
                                                    className="size-3.5 rounded-full"
                                                    style={{ background: p.tokens.accent }}
                                                />
                                            </span>
                                            <span>
                                                <span className="block text-[14px] font-semibold">{p.name}</span>
                                                <span className="block text-[12px] text-muted">{p.line}</span>
                                            </span>
                                        </button>
                                    </li>
                                );
                            })}
                        </ul>
                    </div>
                ))}
                {theme.follow && (
                    <p className="text-[13px] text-muted">
                        {tr('Palette de nuit')} : {PALETTES.find((p) => p.id === theme.night)?.name}
                    </p>
                )}
            </Section>
        </AppLayout>
    );
}
