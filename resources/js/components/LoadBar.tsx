import type { Load } from '@/types/brain';
import { t as tr } from '@/lib/i18n';

// One day's load: the ink-outlined track is the free time; todos and routines in the accent, the agenda as a light
// tint, late work in red; an overload runs on past the outline in red. `scale` shares one minute
// scale between several bars.
export default function LoadBar({ load, scale, thin }: { load: Load; scale?: number; thin?: boolean }) {
    const max = scale ?? Math.max(load.cap, load.total, 1);
    const pct = (m: number) => `${Math.min(100, (m / max) * 100)}%`;
    const over = load.level === 'over';

    return (
        <div
            role="img"
            aria-label={tr(load.phrase)}
            title={tr(load.phrase)}
            className={`relative w-full ${thin ? 'h-2.5' : 'h-4'}`}
        >
            <div
                className="absolute inset-y-0 left-0 rounded-sm border-2 border-ink"
                style={{ width: pct(load.cap) }}
            />
            <div className="absolute inset-y-0.5 left-0.5 flex overflow-hidden" style={{ width: pct(load.total) }}>
                <span className={over ? 'bg-late' : 'bg-accent-strong'} style={{ flexGrow: load.own }} />
                <span className="bg-late" style={{ flexGrow: load.late }} />
                <span className="bg-info" style={{ flexGrow: load.busy }} />
            </div>
        </div>
    );
}

export function levelClass(level: Load['level']) {
    return level === 'over' ? 'text-late-ink' : level === 'high' ? 'text-high-ink' : 'text-muted';
}
