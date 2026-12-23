// Copia todo el arte del 2Moons original a frontend/static/original/
// conservando la estructura de directorios de 2Moons/.
import { mkdirSync, readdirSync, copyFileSync, statSync } from 'node:fs';
import { dirname, join, relative, extname } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const srcRoot = join(root, '2Moons');
const outRoot = join(root, 'frontend', 'static', 'original');
const exts = new Set(['.png', '.jpg', '.jpeg', '.gif', '.svg', '.webp']);
const skip = /(^|\\)(tinymce|scripts\\base|chat\\js)(\\|$)/;

let count = 0;
let bytes = 0;
function walk(dir) {
	for (const entry of readdirSync(dir, { withFileTypes: true })) {
		const full = join(dir, entry.name);
		const rel = relative(srcRoot, full);
		if (skip.test(rel)) continue;
		if (entry.isDirectory()) {
			walk(full);
		} else if (exts.has(extname(entry.name).toLowerCase())) {
			const target = join(outRoot, rel);
			mkdirSync(dirname(target), { recursive: true });
			copyFileSync(full, target);
			count++;
			bytes += statSync(full).size;
		}
	}
}
walk(srcRoot);
console.log(`arte original copiado: ${count} ficheros, ${(bytes / 1024 / 1024).toFixed(2)} MB`);
