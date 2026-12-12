import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { setLang } from '@/lib/i18n';
import { router } from '@inertiajs/react';
import { browserSend, flush } from '@/lib/outbox';
import { applyTheme, watchSystem } from '@/lib/theme';

// the language and the palette before the first render: the page's JSON says the language, the device the palette
const page = document.querySelector('script[data-page]')?.textContent;
try {
    setLang((JSON.parse(page ?? '{}') as { props?: { lang?: string } }).props?.lang);
} catch {
    setLang('fr');
}
applyTheme();
watchSystem();

void createInertiaApp({
    serverHead: true,
    // the progress bar injects a <style> element, which the CSP (style-src 'self', no inline) refuses
    progress: false,
});

// offline: the service worker keeps the pages seen; ticks made offline go out when the network is back
if ('serviceWorker' in navigator) void navigator.serviceWorker.register('/sw.js');
async function sendPending() {
    if (!navigator.onLine) return;
    if ((await flush(localStorage, browserSend)) > 0) router.reload();
    window.dispatchEvent(new Event('outbox'));
}
window.addEventListener('online', () => void sendPending());
void sendPending();
