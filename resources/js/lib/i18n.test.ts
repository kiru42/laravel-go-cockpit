import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { expect, test } from 'vite-plus/test';
import { EN, setLang, t } from './i18n';

const sources = (dir: string): string[] =>
    readdirSync(dir).flatMap((f) => {
        const p = join(dir, f);
        return statSync(p).isDirectory() ? sources(p) : p.endsWith('.tsx') ? [p] : [];
    });

test('every French text on screen has its English', () => {
    const missing: string[] = [];
    for (const f of sources(join(__dirname, '..'))) {
        for (const m of readFileSync(f, 'utf8').matchAll(/\btr\((['"])((?:(?!\1).)+)\1\)/g)) {
            if (!(m[2].replace(/\\'/g, "'") in EN)) missing.push(`${f}: ${m[2]}`);
        }
    }
    expect(missing).toEqual([]);
});

test('the texts the server composes turn English, with no brain syntax', () => {
    setLang('en');
    const samples: [string, string][] = [
        ['1h prévues · 30 min en retard · 6h libres · reste 4h30', '1h planned · 30 min late · 6h free · 4h30 left'],
        [
            '2h10 prévues · 30 min libres · dépasse de 1h40 — au-delà du temps libre',
            '2h10 planned · 30 min free · 1h40 over — past the free time',
        ],
        ['7 déc.', '7 Dec'],
        ['15 janv. 2027', '15 Jan 2027'],
        ['nov. 2026', 'Nov 2026'],
        ['T1 2027', 'Q1 2027'],
        ['3×/semaine', '3×/week'],
        ['le mardi', 'on Tuesdays'],
        ['lun, jeu', 'Mon, Thu'],
        ['échéance dans 7 j', 'due in 7 d'],
        ['Fait : Call the bank', 'Done: Call the bank'],
        ['Reportée au 22 déc. : Ship', 'Moved to 22 Dec: Ship'],
        ['En retard sur le plan (3 attendus)', 'Behind plan (3 expected)'],
    ];
    for (const [fr, en] of samples) expect(t(fr)).toBe(en);
    for (const en of Object.values(EN)) expect(en).not.toMatch(/\[\w+::|\.md\b/);
    setLang('fr');
    expect(t('Fait : x')).toBe('Fait : x');
});
