import { expect, test } from 'vite-plus/test';
import { enqueue, flush, pending, type Pending } from './outbox';

const memory = () => {
    const m = new Map<string, string>();
    return { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v) };
};
const tick = (id: string): Pending => ({ url: '/completions', data: { id, hash: 'h' }, label: id });

test('offline ticks are sent in order when the network is back', async () => {
    const store = memory();
    enqueue(store, tick('a'));
    enqueue(store, tick('b'));
    enqueue(store, tick('c'));
    const sent: string[] = [];
    let online = false;
    const send = async (p: Pending) => {
        if (!online && p.label === 'b') throw new TypeError('offline');
        sent.push(p.label);
        return new Response(null, { status: 200 });
    };

    expect(await flush(store, send)).toBe(1); // b fails: b and c wait
    expect(pending(store).map((p) => p.label)).toEqual(['b', 'c']);
    online = true;
    expect(await flush(store, send)).toBe(2);
    expect(sent).toEqual(['a', 'b', 'c']);
    expect(pending(store)).toEqual([]);
});

test('a refusal from the server still leaves the queue', async () => {
    const store = memory();
    enqueue(store, tick('stale'));
    expect(await flush(store, async () => new Response(null, { status: 409 }))).toBe(1);
    expect(pending(store)).toEqual([]);
});
