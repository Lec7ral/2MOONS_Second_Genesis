// Renderizado BBCode inspirado en BBCode.class.php del original, con escape
// estricto de HTML y esquemas de URL limitados a http(s) (sin XSS).

function escapeHtml(s: string): string {
	return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
		.replace(/"/g, '&quot;').replace(/'/g, '&#39;');
}

function safeUrl(url: string): string {
	const trimmed = url.trim();
	return /^https?:\/\/[^\s<>"']+$/i.test(trimmed) ? escapeHtml(trimmed) : '#';
}

export function bbcodeToHtml(input: string | undefined | null): string {
	let text = escapeHtml(input ?? '');
	if (!text) return '';

	// Bloques primero (sin anidar arbitrariamente para evitar recursión maliciosa).
	text = text.replace(/\[code\]([\s\S]*?)\[\/code\]/gi, (_, c: string) => `<code>${c}</code>`);
	text = text.replace(/\[quote(?:=[^\]]+)?\]([\s\S]*?)\[\/quote\]/gi,
		(_, q: string) => `<blockquote>${q}</blockquote>`);
	text = text.replace(/\[list\]([\s\S]*?)\[\/list\]/gi, (_, l: string) =>
		`<ul>${l.replace(/\[\*\]/gi, '<li>').replace(/<\/li>(\s*<li>)/g, '</li>$1')}</ul>`);

	// Estilos y enlaces.
	text = text.replace(/\[b\]([\s\S]*?)\[\/b\]/gi, '<strong>$1</strong>');
	text = text.replace(/\[i\]([\s\S]*?)\[\/i\]/gi, '<em>$1</em>');
	text = text.replace(/\[u\]([\s\S]*?)\[\/u\]/gi, '<u>$1</u>');
	text = text.replace(/\[s\]([\s\S]*?)\[\/s\]/gi, '<s>$1</s>');
	text = text.replace(/\[color=(#[0-9a-f]{3,8}|[a-z]{3,20})\]([\s\S]*?)\[\/color\]/gi,
		(_, color: string, inner: string) => `<span style="color:${color.toLowerCase()}">${inner}</span>`);
	text = text.replace(/\[url=([^\]]+)\]([\s\S]*?)\[\/url\]/gi,
		(_, url: string, label: string) => `<a href="${safeUrl(url)}" target="_blank" rel="noopener noreferrer">${label}</a>`);
	text = text.replace(/\[url\]([\s\S]*?)\[\/url\]/gi,
		(_, url: string) => `<a href="${safeUrl(url)}" target="_blank" rel="noopener noreferrer">${url}</a>`);
	text = text.replace(/\[img\]([\s\S]*?)\[\/img\]/gi,
		(_, url: string) => /^https?:\/\/[^\s<>"']+$/i.test(url.trim())
			? `<img src="${escapeHtml(url.trim())}" alt="" loading="lazy" style="max-width:100%"/>`
			: '');

	return text.replace(/\n/g, '<br/>');
}
