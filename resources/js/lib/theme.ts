import { DEFAULT_NIGHT, DEFAULT_PALETTE, PALETTES } from './palettes';

// The theme (as the TS cockpit's theme-choice): one palette, and « Suivre le système » — the chosen palette by
// day, the night palette (a dark one, Nuit & citron unless picked) while the device is dark. Kept per device.
const KEYS = { palette: 'cockpit-go.palette', night: 'cockpit-go.night-palette', follow: 'cockpit-go.follow-system' };

export interface ThemeChoice {
    palette: string;
    night: string;
    follow: boolean;
}

const known = (id: string | null, fallback: string) => (id && PALETTES.some((p) => p.id === id) ? id : fallback);

export function readTheme(): ThemeChoice {
    return {
        palette: known(localStorage.getItem(KEYS.palette), DEFAULT_PALETTE),
        night: known(localStorage.getItem(KEYS.night), DEFAULT_NIGHT),
        follow: localStorage.getItem(KEYS.follow) !== '0',
    };
}

/** The palette shown: the night palette while following a dark system, else the chosen one. */
export function shownPalette(c: ThemeChoice, systemDark: boolean): string {
    return c.follow && systemDark ? c.night : c.palette;
}

export function applyTheme() {
    const dark = window.matchMedia('(prefers-color-scheme: dark)').matches;
    document.documentElement.dataset.palette = shownPalette(readTheme(), dark);
}

export function saveTheme(c: ThemeChoice) {
    localStorage.setItem(KEYS.palette, c.palette);
    localStorage.setItem(KEYS.night, c.night);
    localStorage.setItem(KEYS.follow, c.follow ? '1' : '0');
    applyTheme();
}

export function watchSystem() {
    window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', applyTheme);
}
