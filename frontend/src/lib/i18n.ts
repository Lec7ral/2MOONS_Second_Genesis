import translations from './translations.json';

export const SUPPORTED_LANGS = ['es', 'en', 'de', 'fr', 'pt', 'pl', 'ru', 'tr', 'cn'] as const;
export type SupportedLang = (typeof SUPPORTED_LANGS)[number];

const dict = translations as Record<string, Record<string, string>>;

// Traducción desde language/<idioma>/INGAME.php del original, con fallback al español.
export function t(lang: string | undefined | null, key: string, fallback: string): string {
	const l = (lang ?? '').toLowerCase().slice(0, 2);
	return dict[l]?.[key] || dict.es?.[key] || dict.en?.[key] || fallback;
}

/** Claves lm_* del menú original para cada módulo del port. */
export const MENU_LABEL_KEYS: Record<string, string> = {
	overview: 'lm_overview', colonies: 'lm_empire', buildings: 'lm_buildings',
	research: 'lm_research', shipyard: 'lm_shipshard', officiers: 'lm_officiers',
	talents: 'lm_officiers', trader: 'lm_trader', techtree: 'lm_technology',
	simulator: 'lm_battlesim', reports: 'lm_fleet', fleet: 'lm_fleet',
	galaxy: 'lm_galaxy', acs: 'lm_fleet', battlehall: 'lm_topkb',
	statistics: 'lm_statistics', records: 'lm_records', sectorzero: 'lm_empire',
	faq: 'lm_faq', changelog: 'lm_changelog', bans: 'lm_banlist',
	messages: 'lm_messages', notes: 'lm_notice', chat: 'lm_chat',
	buddies: 'lm_buddylist', tickets: 'lm_support', settings: 'lm_options'
};

export function flagImage(lang: string): string {
	const codes: Record<string, string> = {
		es: 'es', en: 'gb', de: 'de', fr: 'fr',
		pt: 'pt', pl: 'pl', ru: 'ru', tr: 'tr', cn: 'cn'
	};
	return `/original/styles/resource/images/login/flags/${codes[lang] ?? 'gb'}.png`;
}
