// Ticks made without network: kept on the device, sent in order when the network comes back. The server
// finds each line by its hash, so a line that moved meanwhile is still ticked; one that changed is refused (and
// dropped from the queue: replaying it again would not help).

export interface Pending {
    url: string;
    data: Record<string, string>;
    label: string;
}

export interface Store {
    getItem(key: string): string | null;
    setItem(key: string, value: string): void;
}

const KEY = 'cockpit-go.outbox';

export function pending(store: Store): Pending[] {
    try {
        const list: unknown = JSON.parse(store.getItem(KEY) ?? '[]');
        return Array.isArray(list) ? (list as Pending[]) : [];
    } catch {
        return [];
    }
}

export function enqueue(store: Store, p: Pending) {
    store.setItem(KEY, JSON.stringify([...pending(store), p]));
}

/** Sends the queue in order; stops at the first network failure (the rest waits for the next try). Returns how many
 * were delivered (an answer from the server, even a refusal, delivers). */
export async function flush(store: Store, send: (p: Pending) => Promise<Response>): Promise<number> {
    let done = 0;
    for (;;) {
        const [first, ...rest] = pending(store);
        if (!first) return done;
        try {
            await send(first);
        } catch {
            return done;
        }
        store.setItem(KEY, JSON.stringify(rest));
        done++;
    }
}

const xsrf = () => decodeURIComponent(/(?:^|; )XSRF-TOKEN=([^;]*)/.exec(document.cookie)?.[1] ?? '');

/** The browser's way to send one: a same-origin POST with the CSRF token, as an Inertia form would. */
export const browserSend = (p: Pending) =>
    fetch(p.url, {
        method: 'POST',
        credentials: 'same-origin',
        headers: { 'Content-Type': 'application/json', Accept: 'text/html', 'X-XSRF-TOKEN': xsrf() },
        body: JSON.stringify(p.data),
    });
