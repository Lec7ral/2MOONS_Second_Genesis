// Sincroniza el árbol de requisitos de internal/construction/construction.go
// directamente desde 2Moons/install/install.sql (vars_requriements).
// Uso: node scripts/sync-gamedata.mjs
import { readFileSync, writeFileSync } from 'node:fs';

const sql = readFileSync('2Moons/install/install.sql', 'utf8');
const target = 'internal/construction/construction.go';
const go = readFileSync(target, 'utf8');

const block = sql.match(/INSERT INTO `%PREFIX%vars_requriements`[^;]+;/s);
if (!block) throw new Error('no se encontró vars_requriements');
const reqs = new Map();
for (const m of block[0].matchAll(/\((\d+),\s*(\d+),\s*(\d+)\)/g)) {
  const elem = Number(m[1]), req = Number(m[2]), lvl = Number(m[3]);
  if (!reqs.has(elem)) reqs.set(elem, new Map());
  reqs.get(elem).set(req, lvl);
}

let out = '// Requirements replica fielmente vars_requriements del 2Moons original.\n';
out += '// Sincronizado con: node scripts/sync-gamedata.mjs\n';
out += 'var Requirements = map[int]map[int]int{\n';
for (const [elem, inner] of [...reqs.entries()].sort((a, b) => a[0] - b[0])) {
  const pairs = [...inner.entries()].sort((a, b) => a[0] - b[0])
    .map(([r, l]) => `${r}: ${l}`).join(', ');
  out += `\t${elem}: {${pairs}},\n`;
}
out += '}';

const updated = go.replace(/(\/\/ Requirements[\s\S]*?\r?\n\})\r?\n\r?\n\/\/ Requirement es/, out + '\n\n// Requirement es');
if (!go.includes('// Requirements replica')) throw new Error('no se encontró el bloque Requirements');
writeFileSync(target, updated, 'utf8');

const gamedata = readFileSync('frontend/src/lib/gamedata.ts', 'utf8');
const names = new Map();
for (const m of gamedata.matchAll(/\{\s*id:\s*(\d+),\s*name:\s*'([^']+)'/g)) names.set(Number(m[1]), m[2]);

let ts = '// Requisitos sincronizados desde vars_requriements del 2Moons original.\n';
ts += '// Generado por: node scripts/sync-gamedata.mjs\n';
ts += 'export const REQUIREMENTS: Record<number, Record<number, number>> = {\n';
for (const [elem, inner] of [...reqs.entries()].sort((a, b) => a[0] - b[0])) {
	const pairs = [...inner.entries()].sort((a, b) => a[0] - b[0])
		.map(([r, l]) => `${r}: ${l}`).join(', ');
	ts += `  ${elem}: {${pairs}},\n`;
}
ts += '};\n\n';
ts += 'export const ELEMENT_NAMES: Record<number, string> = {\n';
for (const [id, name] of [...names.entries()].sort((a, b) => a[0] - b[0])) {
	ts += `  ${id}: ${JSON.stringify(name)},\n`;
}
ts += '};\n';
writeFileSync('frontend/src/lib/requirements.ts', ts);
console.log(`Sincronizados ${reqs.size} elementos y ${[...reqs.values()].reduce((a, m) => a + m.size, 0)} requisitos`);
