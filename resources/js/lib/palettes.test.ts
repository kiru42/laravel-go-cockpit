import { expect, test } from 'vite-plus/test';
import { DEFAULT_NIGHT, PALETTES } from './palettes';

// WCAG relative luminance and contrast of two #rrggbb colours
const lum = (hex: string) => {
    const [r, g, b] = [1, 3, 5]
        .map((i) => parseInt(hex.slice(i, i + 2), 16) / 255)
        .map((c) => (c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4));
    return 0.2126 * r + 0.7152 * g + 0.0722 * b;
};
const contrast = (a: string, b: string) => {
    const [x, y] = [lum(a), lum(b)].sort((m, n) => n - m);
    return (x + 0.05) / (y + 0.05);
};

// text over the surfaces it is drawn on
const PAIRS: [string, string][] = [
    ['ink', 'bg'],
    ['ink', 'panel'],
    ['ink', 'sunk'],
    ['muted', 'bg'],
    ['muted', 'panel'],
    ['side-ink', 'side'],
    ['accent-ink', 'accent'],
    ['state-ink', 'done'],
    ['state-ink', 'late'],
    ['state-ink', 'info'],
    ['late-ink', 'panel'],
];

test('the 21 palettes of the cockpit are here, with a dark night palette', () => {
    expect(PALETTES).toHaveLength(21);
    expect(PALETTES.find((p) => p.id === DEFAULT_NIGHT)?.dark).toBe(true);
});

test('every palette keeps text at 4.5:1 at least', () => {
    const low: string[] = [];
    for (const p of PALETTES)
        for (const [fg, bg] of PAIRS) {
            const c = contrast(p.tokens[fg], p.tokens[bg]);
            if (!(c >= 4.5)) low.push(`${p.id}: ${fg} on ${bg} = ${c.toFixed(2)}`);
        }
    expect(low).toEqual([]);
});
