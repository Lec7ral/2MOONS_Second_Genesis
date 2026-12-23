// Sincroniza las traducciones del original (language/*/INGAME.php) a frontend/src/lib/translations.json.
import { readdirSync, readFileSync, writeFileSync, existsSync } from 'node:fs';
import { join } from 'node:path';

const dir = '2Moons/language';
const out = {};
for (const lang of readdirSync(dir, { withFileTypes: true })) {
	if (!lang.isDirectory()) continue;
	const file = join(dir, lang.name, 'INGAME.php');
	if (!existsSync(file)) continue;
	const php = readFileSync(file, 'utf8');
	const map = {};
	for (const m of php.matchAll(/\$LNG\['([A-Za-z0-9_]+)'\]\s*=\s*'((?:\\'|[^'])*)'\s*;/g)) {
		map[m[1]] = m[2].replace(/\\'/g, "'").replace(/\\\\/g, '\\');
	}
	if (Object.keys(map).length > 20) out[lang.name] = map;
}
writeFileSync('frontend/src/lib/translations.json', JSON.stringify(out, null, 0));
console.log(`Sincronizados ${Object.keys(out).length} idiomas (${Object.keys(out.en ?? {}).length} claves en inglés)`);
