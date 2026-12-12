import { router, usePage } from '@inertiajs/react';
import { t as tr } from '@/lib/i18n';
import { useEffect, useState } from 'react';

export interface ToastData {
    message?: string;
    undo?: string;
    error?: string;
}

// The outcome of the last write: « Annuler » reverts its commit; errors stay until closed.
export default function Toast() {
    const flash = usePage().flash as { toast?: ToastData };
    const [toast, setToast] = useState<ToastData | null>(null);

    useEffect(() => {
        if (!flash.toast) return;
        setToast(flash.toast);
        if (flash.toast.error) return;
        const timer = window.setTimeout(() => setToast(null), 8000);
        return () => window.clearTimeout(timer);
    }, [flash.toast]);

    if (!toast) return null;

    return (
        <div
            role={toast.error ? 'alert' : 'status'}
            className={`fixed inset-x-3 bottom-20 z-50 mx-auto flex max-w-md items-center gap-3 rounded-xl border-2 border-ink px-4 py-3 text-[14.5px] shadow-hard-sm md:bottom-6 ${
                toast.error ? 'bg-late' : 'bg-panel'
            }`}
        >
            <span className="line-clamp-3 flex-1">{tr(toast.error ?? toast.message ?? '')}</span>
            {toast.undo && (
                <button
                    type="button"
                    className="min-h-10 rounded-lg border-2 border-ink bg-accent px-3 font-semibold"
                    onClick={() => {
                        setToast(null);
                        router.post('/undo', { sha: toast.undo }, { preserveScroll: true });
                    }}
                >
                    {tr('Annuler')}
                </button>
            )}
            <button
                type="button"
                aria-label={tr('Fermer')}
                className="min-h-10 min-w-10 rounded-lg text-muted hover:text-ink"
                onClick={() => setToast(null)}
            >
                ✕
            </button>
        </div>
    );
}
