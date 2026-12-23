// Genera el arte vectorial de Second Genesis en frontend/static/images.
// Reproducible: node scripts/generate-art.mjs
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const outDir = join(root, 'frontend', 'static', 'images');
mkdirSync(outDir, { recursive: true });

function prng(seed) {
	let s = seed >>> 0;
	return () => {
		s = (s * 1664525 + 1013904223) >>> 0;
		return s / 4294967296;
	};
}

function stars(count, seed, w, h) {
	const rand = prng(seed);
	let out = '';
	for (let i = 0; i < count; i++) {
		const x = (rand() * w).toFixed(1);
		const y = (rand() * h).toFixed(1);
		const r = (0.4 + rand() * 1.5).toFixed(2);
		const o = (0.25 + rand() * 0.7).toFixed(2);
		const tint = rand() > 0.82 ? '#bae6fd' : rand() > 0.65 ? '#fde68a' : '#ffffff';
		out += `<circle cx="${x}" cy="${y}" r="${r}" fill="${tint}" opacity="${o}"/>`;
	}
	return out;
}

function nebula() {
	const w = 1600, h = 900;
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${w} ${h}" preserveAspectRatio="xMidYMid slice">
<defs>
  <radialGradient id="n1" cx="22%" cy="18%" r="55%"><stop stop-color="#0e7490" stop-opacity=".34"/><stop offset=".55" stop-color="#164e63" stop-opacity=".14"/><stop offset="1" stop-color="#020617" stop-opacity="0"/></radialGradient>
  <radialGradient id="n2" cx="78%" cy="72%" r="50%"><stop stop-color="#6d28d9" stop-opacity=".22"/><stop offset=".6" stop-color="#312e81" stop-opacity=".08"/><stop offset="1" stop-color="#020617" stop-opacity="0"/></radialGradient>
  <radialGradient id="n3" cx="55%" cy="45%" r="38%"><stop stop-color="#22d3ee" stop-opacity=".09"/><stop offset="1" stop-color="#020617" stop-opacity="0"/></radialGradient>
  <filter id="cloud" x="-20%" y="-20%" width="140%" height="140%">
    <feTurbulence type="fractalNoise" baseFrequency="0.004 0.009" numOctaves="5" seed="17" result="t"/>
    <feColorMatrix in="t" type="matrix" values="0 0 0 0 0.12  0 0 0 0 0.55  0 0 0 0 0.72  0 0 0 0.45 -0.18"/>
    <feGaussianBlur stdDeviation="18"/>
  </filter>
  <filter id="glow"><feGaussianBlur stdDeviation="6"/></filter>
</defs>
<rect width="${w}" height="${h}" fill="#040814"/>
<rect width="${w}" height="${h}" fill="url(#n1)"/>
<rect width="${w}" height="${h}" fill="url(#n2)"/>
<rect width="${w}" height="${h}" fill="url(#n3)"/>
<rect width="${w}" height="${h}" filter="url(#cloud)" opacity=".55"/>
<g>${stars(220, 9021, w, h)}</g>
<g fill="none" stroke="#38bdf8" opacity=".09">
  <ellipse cx="800" cy="450" rx="720" ry="240" transform="rotate(-14 800 450)" stroke-width="1"/>
  <ellipse cx="800" cy="450" rx="520" ry="170" transform="rotate(-14 800 450)" stroke-width="0.7"/>
</g>
<circle cx="1280" cy="210" r="3" fill="#e0f2fe" filter="url(#glow)"/>
</svg>`;
}

function planet(opts) {
	const {
		seed, base, mid, dark, light, atmosphere, bandColor,
		kind = 'terran', cloudOpacity = 0.35, craters = false
	} = opts;
	const S = 512, c = 256, r = 182;
	const rand = prng(seed);

	let surface = '';
	if (kind === 'terran' || kind === 'ice') {
		surface = `
    <filter id="terrain" x="-10%" y="-10%" width="120%" height="120%">
      <feTurbulence type="fractalNoise" baseFrequency="${kind === 'ice' ? '0.018' : '0.014 0.02'}" numOctaves="6" seed="${seed}" result="noise"/>
      <feColorMatrix in="noise" type="matrix" values="0 0 0 0 ${light[0]}  0 0 0 0 ${light[1]}  0 0 0 0 ${light[2]}  0 0 0 1.4 -0.35" result="colored"/>
      <feComposite in="colored" in2="SourceGraphic" operator="in"/>
    </filter>
    <circle cx="${c}" cy="${c}" r="${r}" fill="url(#sphere)" filter="url(#terrain)" opacity=".9"/>`;
	} else if (kind === 'desert') {
		let bands = '';
		for (let i = 0; i < 14; i++) {
			const y = 90 + i * 24 + rand() * 8;
			bands += `<path d="M60 ${y} Q ${160 + rand() * 60} ${y - 14}, ${c} ${y + rand() * 10} T 452 ${y + rand() * 12}" fill="none" stroke="${bandColor}" stroke-width="${(3 + rand() * 10).toFixed(1)}" opacity="${(0.08 + rand() * 0.16).toFixed(2)}"/>`;
		}
		surface = `<circle cx="${c}" cy="${c}" r="${r}" fill="url(#sphere)"/><g clip-path="url(#disc)">${bands}</g>`;
	} else if (kind === 'lava') {
		let veins = '';
		for (let i = 0; i < 22; i++) {
			const x = 90 + rand() * 320, y = 90 + rand() * 320;
			const dx = (rand() - 0.5) * 110, dy = (rand() - 0.5) * 110;
			veins += `<path d="M${x.toFixed(0)} ${y.toFixed(0)} q ${(dx / 2).toFixed(0)} ${(dy / 3).toFixed(0)} ${dx.toFixed(0)} ${dy.toFixed(0)}" fill="none" stroke="#fb923c" stroke-width="${(1 + rand() * 3).toFixed(1)}" opacity="${(0.45 + rand() * 0.5).toFixed(2)}" stroke-linecap="round"/>`;
		}
		surface = `<circle cx="${c}" cy="${c}" r="${r}" fill="url(#sphere)"/>
      <g clip-path="url(#disc)" filter="url(#lavaGlow)">${veins}</g>`;
	} else {
		surface = `<circle cx="${c}" cy="${c}" r="${r}" fill="url(#sphere)"/>`;
	}

	let craterMarkup = '';
	if (craters) {
		for (let i = 0; i < 26; i++) {
			const angle = rand() * Math.PI * 2;
			const dist = Math.sqrt(rand()) * (r - 28);
			const x = c + Math.cos(angle) * dist;
			const y = c + Math.sin(angle) * dist;
			const cr = 4 + rand() * 18;
			craterMarkup += `<g opacity="${(0.3 + rand() * 0.45).toFixed(2)}">
        <circle cx="${x.toFixed(1)}" cy="${y.toFixed(1)}" r="${cr.toFixed(1)}" fill="${dark}" stroke="${light}" stroke-opacity=".35" stroke-width="1"/>
        <circle cx="${(x + cr * 0.18).toFixed(1)}" cy="${(y + cr * 0.18).toFixed(1)}" r="${(cr * 0.72).toFixed(1)}" fill="#050914" opacity=".4"/>
      </g>`;
		}
	}

	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${S} ${S}">
<defs>
  <radialGradient id="sphere" cx="34%" cy="30%" r="72%">
    <stop offset="0%" stop-color="${light}"/>
    <stop offset="38%" stop-color="${mid}"/>
    <stop offset="78%" stop-color="${base}"/>
    <stop offset="100%" stop-color="${dark}"/>
  </radialGradient>
  <radialGradient id="halo" cx="50%" cy="50%" r="50%">
    <stop offset="68%" stop-color="${atmosphere}" stop-opacity="0"/>
    <stop offset="82%" stop-color="${atmosphere}" stop-opacity=".45"/>
    <stop offset="92%" stop-color="${atmosphere}" stop-opacity=".18"/>
    <stop offset="100%" stop-color="${atmosphere}" stop-opacity="0"/>
  </radialGradient>
  <linearGradient id="shade" x1="0%" y1="0%" x2="100%" y2="100%">
    <stop offset="0%" stop-color="#ffffff" stop-opacity=".14"/>
    <stop offset="48%" stop-color="#000000" stop-opacity="0"/>
    <stop offset="80%" stop-color="#020617" stop-opacity=".55"/>
    <stop offset="100%" stop-color="#01040c" stop-opacity=".9"/>
  </linearGradient>
  <filter id="clouds" x="-10%" y="-10%" width="120%" height="120%">
    <feTurbulence type="fractalNoise" baseFrequency="0.012 0.03" numOctaves="5" seed="${seed + 7}" result="n"/>
    <feColorMatrix in="n" type="matrix" values="0 0 0 0 1  0 0 0 0 1  0 0 0 0 1  0 0 0 1.6 -0.55"/>
    <feComposite in2="SourceGraphic" operator="in"/>
  </filter>
  <filter id="lavaGlow" x="-20%" y="-20%" width="140%" height="140%"><feGaussianBlur stdDeviation="2.4"/></filter>
  <clipPath id="disc"><circle cx="${c}" cy="${c}" r="${r}"/></clipPath>
</defs>
<circle cx="${c}" cy="${c}" r="${r + 28}" fill="url(#halo)"/>
${surface}
<g clip-path="url(#disc)">${craterMarkup}</g>
${cloudOpacity > 0 ? `<g clip-path="url(#disc)" opacity="${cloudOpacity}" filter="url(#clouds)"><circle cx="${c}" cy="${c}" r="${r}" fill="#ffffff"/></g>` : ''}
<circle cx="${c}" cy="${c}" r="${r}" fill="url(#shade)"/>
<circle cx="${c}" cy="${c}" r="${r}" fill="none" stroke="${atmosphere}" stroke-opacity=".35" stroke-width="1.2"/>
</svg>`;
}

function dock() {
	const w = 1600, h = 900;
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${w} ${h}" preserveAspectRatio="xMidYMid slice">
<defs>
  <radialGradient id="space" cx="70%" cy="35%" r="80%"><stop stop-color="#0d2540"/><stop offset=".6" stop-color="#071226"/><stop offset="1" stop-color="#030712"/></radialGradient>
  <radialGradient id="homeworld" cx="30%" cy="28%" r="70%"><stop stop-color="#67e8f9"/><stop offset=".45" stop-color="#0369a1"/><stop offset=".85" stop-color="#082f49"/><stop offset="1" stop-color="#020617"/></radialGradient>
  <linearGradient id="metal" x1="0" y1="0" x2="1" y2="1"><stop stop-color="#64748b"/><stop offset=".5" stop-color="#334155"/><stop offset="1" stop-color="#0f172a"/></linearGradient>
  <linearGradient id="solar" x1="0" y1="0" x2="1" y2="1"><stop stop-color="#1e3a8a"/><stop offset="1" stop-color="#0c4a6e"/></linearGradient>
  <filter id="glow"><feGaussianBlur stdDeviation="8"/></filter>
</defs>
<rect width="${w}" height="${h}" fill="url(#space)"/>
<g>${stars(180, 4421, w, h)}</g>
<circle cx="1320" cy="770" r="430" fill="url(#homeworld)" opacity=".72"/>
<circle cx="1320" cy="770" r="440" fill="none" stroke="#38bdf8" stroke-opacity=".25" stroke-width="5"/>
<g transform="translate(720 430)">
  <ellipse cx="0" cy="0" rx="420" ry="120" fill="none" stroke="#475569" stroke-width="18" opacity=".85" transform="rotate(-12)"/>
  <ellipse cx="0" cy="0" rx="420" ry="120" fill="none" stroke="#38bdf8" stroke-width="2" opacity=".35" transform="rotate(-12)"/>
  <ellipse cx="0" cy="0" rx="300" ry="80" fill="none" stroke="#64748b" stroke-width="10" opacity=".7" transform="rotate(-12)"/>
  <g transform="rotate(-12)">
    <rect x="-40" y="-24" width="80" height="48" rx="6" fill="url(#metal)" stroke="#94a3b8"/>
    <rect x="30" y="-190" width="70" height="380" rx="3" fill="url(#solar)" stroke="#38bdf8" stroke-opacity=".5"/>
    <rect x="-100" y="-190" width="70" height="380" rx="3" fill="url(#solar)" stroke="#38bdf8" stroke-opacity=".5"/>
    <rect x="-235" y="-150" width="130" height="30" rx="2" fill="url(#solar)" stroke="#38bdf8" stroke-opacity=".4"/>
    <rect x="105" y="-150" width="130" height="30" rx="2" fill="url(#solar)" stroke="#38bdf8" stroke-opacity=".4"/>
    <line x1="-235" y1="-135" x2="-420" y2="-135" stroke="#64748b" stroke-width="4"/>
    <line x1="235" y1="-135" x2="420" y2="-135" stroke="#64748b" stroke-width="4"/>
    <circle cx="0" cy="0" r="16" fill="#38bdf8" filter="url(#glow)"/>
    <circle cx="-235" cy="-135" r="5" fill="#f5b942" filter="url(#glow)"/>
    <circle cx="235" cy="-135" r="5" fill="#f5b942" filter="url(#glow)"/>
  </g>
</g>
<g fill="#cbd5e1" opacity=".9">
  <path d="M240 250 l38 0 l14 8 l-14 8 l-38 0 l-18 -8 z"/>
  <path d="M250 250 l-42 0" stroke="#38bdf8" stroke-width="2" opacity=".6"/>
  <path d="M1180 310 l30 0 l12 7 l-12 7 l-30 0 l-14 -7 z"/>
  <path d="M1190 310 l-48 0" stroke="#f5b942" stroke-width="2" opacity=".5"/>
</g>
</svg>`;
}

function uiIcon(kind) {
	const glyphs = {
		overview: '<circle cx="32" cy="32" r="9"/><path d="M32 8v10M32 46v10M8 32h10M46 32h10M15 15l7 7M42 42l7 7M49 15l-7 7M22 42l-7 7"/>',
		buildings: '<path d="M12 52V28l12-8 12 8v24zM36 52V20l14 8v24z"/><path d="M18 36h6M18 44h6M42 32h4M42 40h4"/>',
		research: '<circle cx="32" cy="32" r="6"/><ellipse cx="32" cy="32" rx="22" ry="9" transform="rotate(-25 32 32)"/><ellipse cx="32" cy="32" rx="22" ry="9" transform="rotate(25 32 32)"/>',
		shipyard: '<path d="M10 48l18-26 24 18-14 12z"/><path d="M28 22l-6-10 14 6M24 46l-8 8"/>',
		officiers: '<path d="M32 8l18 8v18c0 12-8 19-18 24-10-5-18-12-18-24V16z"/><path d="M24 32l5 5 10-11"/>',
		fleet: '<path d="M10 46L32 12l22 34-22-10z"/><path d="M32 36v18"/>',
		galaxy: '<circle cx="32" cy="32" r="7"/><ellipse cx="32" cy="32" rx="24" ry="11" transform="rotate(-18 32 32)"/><circle cx="53" cy="23" r="2"/>',
		colonies: '<circle cx="22" cy="24" r="9"/><circle cx="46" cy="42" r="12"/><path d="M28 30l10 6"/>',
		messages: '<rect x="8" y="14" width="48" height="34" rx="4"/><path d="M8 18l24 18 24-18"/>',
		notes: '<path d="M16 8h26l10 10v38H16z"/><path d="M42 8v10h10M23 28h18M23 36h18M23 44h12"/>',
		chat: '<path d="M10 14h44v28H28l-12 10v-10h-6z"/><circle cx="24" cy="28" r="2"/><circle cx="32" cy="28" r="2"/><circle cx="40" cy="28" r="2"/>',
		buddies: '<circle cx="24" cy="24" r="8"/><circle cx="43" cy="26" r="6"/><path d="M10 52c0-9 6-14 14-14s14 5 14 14M38 40c7 0 14 4 14 12"/>',
		tickets: '<rect x="10" y="12" width="44" height="40" rx="4"/><path d="M18 24h28M18 32h28M18 40h18"/>',
		records: '<path d="M16 52V32M28 52V20M40 52V26M52 52V14"/><path d="M10 52h44"/>',
		trader: '<path d="M12 26h34l-8-8M52 38H18l8 8"/>',
		battlehall: '<path d="M32 8l6 14 15 2-11 10 3 15-13-8-13 8 3-15-11-10 15-2z"/>',
		techtree: '<circle cx="32" cy="12" r="5"/><circle cx="16" cy="40" r="5"/><circle cx="48" cy="40" r="5"/><path d="M32 17v10M16 35l12-8M48 35l-12-8"/>',
		acs: '<path d="M14 48L50 12M14 24l36 24"/><circle cx="32" cy="32" r="9"/>',
		statistics: '<path d="M10 52h44M16 44l10-14 10 8 14-22"/>',
		simulator: '<rect x="8" y="12" width="48" height="34" rx="4"/><path d="M22 46v8M42 46v8M18 52h28M18 28h8M38 28h8"/>',
		reports: '<path d="M16 8h24l10 10v38H16z"/><path d="M40 8v10h10M22 30h20M22 38h20"/>',
		faq: '<circle cx="32" cy="32" r="22"/><path d="M25 25a7 7 0 0 1 14 0c0 5-7 5-7 10M32 43v3"/>',
		changelog: '<path d="M12 14h40M12 26h40M12 38h28M12 50h34"/><circle cx="48" cy="38" r="3"/>',
		bans: '<circle cx="32" cy="32" r="22"/><path d="M16 16l32 32"/>',
		settings: '<circle cx="32" cy="32" r="10"/><path d="M32 8v8M32 48v8M8 32h8M48 32h8M15 15l6 6M43 43l6 6M49 15l-6 6M21 43l-6 6"/>',
		talents: '<path d="M32 8l5 12 13 1-10 9 3 13-11-7-11 7 3-13-10-9 13-1z"/>',
		sectorzero: '<circle cx="32" cy="32" r="8"/><circle cx="32" cy="32" r="20" stroke-dasharray="6 5"/><path d="M32 4v10M32 50v10M4 32h10M50 32h10"/>'
	};
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" fill="none" stroke="#93c5fd" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round">${glyphs[kind] || glyphs.overview}</svg>`;
}

function consoleBg() {
	const w = 1920, h = 1080;
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${w} ${h}" preserveAspectRatio="xMidYMid slice">
<defs>
  <radialGradient id="space" cx="68%" cy="26%" r="85%"><stop stop-color="#102a45"/><stop offset=".48" stop-color="#081528"/><stop offset="1" stop-color="#030712"/></radialGradient>
  <radialGradient id="cyan" cx="18%" cy="18%" r="52%"><stop stop-color="#0e7490" stop-opacity=".34"/><stop offset="1" stop-color="#020617" stop-opacity="0"/></radialGradient>
  <radialGradient id="violet" cx="84%" cy="76%" r="48%"><stop stop-color="#6d28d9" stop-opacity=".26"/><stop offset="1" stop-color="#020617" stop-opacity="0"/></radialGradient>
  <radialGradient id="limb" cx="30%" cy="20%" r="75%"><stop stop-color="#38bdf8" stop-opacity=".45"/><stop offset=".32" stop-color="#0369a1" stop-opacity=".28"/><stop offset=".72" stop-color="#082f49" stop-opacity=".5"/><stop offset="1" stop-color="#020617"/></radialGradient>
  <linearGradient id="shaft" x1="0" y1="0" x2="1" y2="1"><stop stop-color="#38bdf8" stop-opacity=".12"/><stop offset="1" stop-color="#38bdf8" stop-opacity="0"/></linearGradient>
  <pattern id="grid" width="96" height="96" patternUnits="userSpaceOnUse"><path d="M96 0H0V96" fill="none" stroke="#38bdf8" stroke-opacity=".045" stroke-width="1"/></pattern>
  <filter id="cloud" x="-20%" y="-20%" width="140%" height="140%"><feTurbulence type="fractalNoise" baseFrequency="0.003 0.007" numOctaves="5" seed="42" result="t"/><feColorMatrix in="t" type="matrix" values="0 0 0 0 0.15  0 0 0 0 0.55  0 0 0 0 0.72  0 0 0 0.42 -0.16"/><feGaussianBlur stdDeviation="22"/></filter>
  <filter id="glow"><feGaussianBlur stdDeviation="10"/></filter>
</defs>
<rect width="${w}" height="${h}" fill="url(#space)"/>
<rect width="${w}" height="${h}" fill="url(#cyan)"/>
<rect width="${w}" height="${h}" fill="url(#violet)"/>
<rect width="${w}" height="${h}" filter="url(#cloud)" opacity=".52"/>
<rect width="${w}" height="${h}" fill="url(#grid)"/>
<g>${stars(320, 7717, w, h)}</g>
<path d="M1120 -80L1680 1160h260L1380 -80z" fill="url(#shaft)"/>
<circle cx="120" cy="1260" r="690" fill="url(#limb)"/>
<circle cx="120" cy="1260" r="700" fill="none" stroke="#7dd3fc" stroke-opacity=".38" stroke-width="3" filter="url(#glow)"/>
<circle cx="120" cy="1260" r="722" fill="none" stroke="#38bdf8" stroke-opacity=".16" stroke-width="1.5" stroke-dasharray="12 18"/>
<g fill="none" stroke="#7dd3fc" stroke-opacity=".13">
  <ellipse cx="1320" cy="470" rx="640" ry="150" transform="rotate(-16 1320 470)" stroke-width="1.5"/>
  <ellipse cx="1320" cy="470" rx="460" ry="108" transform="rotate(-16 1320 470)" stroke-width="1"/>
  <ellipse cx="1320" cy="470" rx="280" ry="66" transform="rotate(-16 1320 470)" stroke-width="1"/>
</g>
<g fill="none" stroke="#f5b942" stroke-opacity=".18" stroke-width="1">
  <circle cx="1500" cy="190" r="56"/><circle cx="1500" cy="190" r="76" stroke-dasharray="6 10"/>
  <path d="M1500 100v24M1500 256v24M1410 190h24M1566 190h24"/>
</g>
<g fill="#cbd5e1" opacity=".72">
  <path d="M980 240l34 0 12 7-12 7-34 0-14-7z"/><path d="M990 247l-40 0" stroke="#38bdf8" stroke-width="1.5"/>
  <path d="M1640 680l26 0 10 6-10 6-26 0-12-6z"/><path d="M1650 686l-32 0" stroke="#f5b942" stroke-width="1.5"/>
</g>
</svg>`;
}

const uiFiles = {};
for (const name of ['overview', 'buildings', 'research', 'shipyard', 'officiers', 'talents', 'fleet', 'galaxy', 'colonies', 'messages', 'notes', 'chat', 'buddies', 'tickets', 'records', 'trader', 'battlehall', 'techtree', 'acs', 'statistics', 'simulator', 'reports', 'faq', 'changelog', 'bans', 'settings', 'sectorzero']) {
	uiFiles[`ui/${name}.svg`] = uiIcon(name);
}

const files = {
	'bg-nebula.svg': nebula(),
	'orbital-dock.svg': dock(),
	...uiFiles,
	'planet-terran.svg': planet({ seed: 11, light: '#67e8f9', mid: '#0ea5e9', base: '#075985', dark: '#082f49', atmosphere: '#7dd3fc', bandColor: '#ffffff', kind: 'terran', cloudOpacity: 0.38 }),
	'planet-desert.svg': planet({ seed: 23, light: '#fde68a', mid: '#d97706', base: '#9a3412', dark: '#431407', atmosphere: '#fbbf24', bandColor: '#fed7aa', kind: 'desert', cloudOpacity: 0.1 }),
	'planet-ice.svg': planet({ seed: 37, light: '#e0f2fe', mid: '#7dd3fc', base: '#38bdf8', dark: '#1e3a8a', atmosphere: '#bae6fd', bandColor: '#ffffff', kind: 'ice', cloudOpacity: 0.22 }),
	'planet-lava.svg': planet({ seed: 53, light: '#fdba74', mid: '#7c2d12', base: '#292524', dark: '#0c0a09', atmosphere: '#f97316', bandColor: '#f97316', kind: 'lava', cloudOpacity: 0 }),
	'moon.svg': planet({ seed: 71, light: '#e2e8f0', mid: '#94a3b8', base: '#475569', dark: '#1e293b', atmosphere: '#93c5fd', bandColor: '#cbd5e1', kind: 'moon', cloudOpacity: 0, craters: true })
};

for (const [name, svg] of Object.entries(files)) {
	const target = join(outDir, name);
	mkdirSync(dirname(target), { recursive: true });
	writeFileSync(target, svg, 'utf8');
}
console.log(`generados ${Object.keys(files).length} recursos vectoriales de interfaz`);

