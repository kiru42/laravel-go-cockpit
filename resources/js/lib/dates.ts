import { locale } from '@/lib/i18n';

const fmt = (opts: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat(locale(), { ...opts, timeZone: 'UTC' });
const at = (iso: string) => new Date(`${iso}T00:00:00Z`);

export const dayTitle = (iso: string) => fmt({ weekday: 'long', day: 'numeric', month: 'long' }).format(at(iso));
export const dayShort = (iso: string) => fmt({ weekday: 'short', day: 'numeric' }).format(at(iso));
export const weekday = (iso: string) => fmt({ weekday: 'short' }).format(at(iso));
export const monthTitle = (iso: string) => fmt({ month: 'long', year: 'numeric' }).format(at(iso));
export const dayNumber = (iso: string) => String(at(iso).getUTCDate());
