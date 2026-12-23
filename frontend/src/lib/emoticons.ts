export const EMOTICONS = ["angel","confused","cool","crying","devilish","eek","error","favorite","glasses","grin","help","idea","important","kiss","monkey","plain","razz","sad","smile","smile-big","surprise","warning","wink"];

const set = new Set(EMOTICONS);

export function emoticonHtml(text: string | undefined | null): string {
	const safe = (text ?? '').replace(/&/g, '&amp;').replace(/</g, '&lt;')
		.replace(/>/g, '&gt;').replace(/"/g, '&quot;');
	return safe.replace(/:([a-z0-9_-]+):/gi, (match: string, name: string) =>
		set.has(name.toLowerCase())
			? `<img src="/original/chat/img/emoticons/${name.toLowerCase()}.png" alt=":${name}:" style="width:18px;height:18px;vertical-align:middle"/>`
			: match);
}
