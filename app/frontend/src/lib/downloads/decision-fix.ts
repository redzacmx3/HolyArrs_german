// Which fix a download waiting for a decision leads with, and how its reason reads.
import type { Decision } from '../core/types.ts';
import { serverWords } from '#lib/core/i18n/server-words.ts';
import { t } from '#lib/core/i18n/i18n.svelte.ts';
import { cap } from './history-lines.ts';
import { showsReview } from './sections.ts';

export type Fix = 'edition' | 'version' | 'hand' | 'search' | 'folder' | 'import' | 'match' | 'again' | 'replace';

type D = Pick<Decision, 'kind' | 'why' | 'download_id' | 'reason'> & Partial<Pick<Decision, 'import_file' | 'import_folder' | 'in_the_way'>>;

// A placing that failed: what follows the lead may hold the system's words and file paths, which are never read for what to fix.
const placingFailed = (r: string) => /^\s*the file (for .+? )?could not be placed\b/i.test(r);
// The importer refused the file in place of the copy that is already there.
const copyInPlace = (r: string) => !placingFailed(r) && /copy in place/i.test(r);
// The importer could not settle the edition (the lines of copyRefusal), which Set edition can fix.
const editionRefusal = (r: string) => /^\s*(edition (is|does)\b|file and release name disagree about the edition)/i.test(r);

// The files could not be read because no save folder or path pair is set up, or the one set up leads nowhere (Settings > Downloaders).
const noSaveFolder = (r: string) => !placingFailed(r) && /HOLYARRS_SAVE_PATH|where the Downloader says it is/.test(r);

// HolyArrs may not read the downloaded file or write to the Library folder: a permission the person gives outside HolyArrs.
const noAccess = (r: string) => /^\s*HolyArrs may not (read the downloaded file|write to the folder this file goes to)/i.test(r);

// The same download can be imported again once the person fixed the folder, the mount or the permission the reason names (importer.CanImportAgain).
// The import gave up on a fault that may have passed; the same download can be imported again.
const gaveUp = (r: string) => /^\s*the file could not be placed: something went wrong; see the log\.?\s*$/i.test(r);
// Reading the download folder took longer than its time limit; trying again may read it.
const slowRead = (r: string) => /^\s*reading the download folder took too long; try again\.?\s*$/i.test(r);

export function canImportAgain(d: D): boolean {
	const r = d.reason ?? '';
	return !!d.download_id && (noSaveFolder(r) || noAccess(r) || gaveUp(r) || slowRead(r));
}

// No file matched: the same download can also be imported again from the menu (its archives are unpacked again); Import files by hand still leads.
const noMatchAgain = (r: string) => /^\s*no file in the download matched (this movie|an episode|a track); match the files by hand\.?\s*$/i.test(r);

// Import again is offered: as the lead fix (canImportAgain) or, when no file matched, in the menu.
export function mayImportAgain(d: D): boolean {
	return canImportAgain(d) || (!!d.download_id && noMatchAgain(d.reason ?? ''));
}

// Import again shows as its own button beside a lead fix that is something else, so it is found without opening the menu.
export function importAgainBeside(d: D, fix: Fix): boolean {
	return fix !== 'again' && mayImportAgain(d);
}

// Whole minutes until the import is tried again on its own, at least 1 (the try runs on the next minute's pass); null when it waits for a person.
export function retryMinutes(retryAt: string | undefined, now: number): number | null {
	const at = retryAt ? Date.parse(retryAt) : NaN;
	if (Number.isNaN(at)) return null;
	return Math.max(1, Math.ceil((at - now) / 60_000));
}

// Every file of one download waits on the same reason Import again answers: one press imports the whole download again.
export function packImportAgain(items: D[]): boolean {
	const [a] = items;
	if (!a || !canImportAgain(a)) return false;
	const r = (a.reason ?? '').trim();
	return items.every((d) => d.download_id === a.download_id && (d.reason ?? '').trim() === r);
}

// No file in the download matched what it was grabbed for (importer/unread_reason.go), old wording too: which one.
export function noMatchKind(r: string): 'movie' | 'episode' | 'track' | '' {
	const m = /^(?:no file in the download matched (this movie|an episode|a track)|nothing in the download could be matched to (an episode|a track)|nothing could be placed[;.]|nothing could be placed$)/i.exec(r.trim());
	if (!m) return '';
	const w = (m[1] ?? m[2] ?? '').toLowerCase();
	return w === 'an episode' ? 'episode' : w === 'a track' ? 'track' : 'movie';
}

// The importer refused a file the Downloader placed outside the download folder (importer refusedMedia).
export const refusedOutside = (r: string) => /^HolyArrs refused .+: the Downloader reported a file outside the download folder\.?$/.test(r.trim());

// The refused file line in the picked language; the API ends it with a full stop the stored line has not.
export function refusedLine(r: string): string {
	const dot = r.endsWith('.');
	const line = serverWords(dot ? r.slice(0, -1) : r);
	return dot && !line.endsWith('.') ? line + '.' : line;
}

export function decisionFix(d: D): Fix {
	const r = d.reason ?? '';
	if (noSaveFolder(r)) return 'folder';
	// A file HolyArrs did not place sits where this one goes: Replace it leads, Keep the one there sits beside it.
	if (d.in_the_way && d.download_id) return 'replace';
	if (d.kind === 'movie' && d.download_id && editionRefusal(r)) return 'edition';
	if (d.kind === 'movie' && copyInPlace(r)) return 'version';
	// The movie's download holds one video: the person can say it is this movie.
	if (d.kind === 'movie' && d.import_file) return 'import';
	// A permission was missing: once given, the same download is imported again.
	if (canImportAgain(d)) return 'again';
	// Nothing matched: Import files by hand opens on the download's folder to match its files.
	if (d.import_folder && (noMatchKind(r) || refusedOutside(r))) return 'match';
	if (d.why === 'conflict' || d.why === 'taken') return 'hand';
	return 'search';
}

// edition: the edition line; copy: the copy in place stays; taken: the files went elsewhere; nomatch: no file matched; refused: a file outside the folder was refused; plain: the reason itself.
export function reasonKind(d: D): 'edition' | 'copy' | 'taken' | 'nomatch' | 'refused' | 'plain' {
	const fix = decisionFix(d);
	if (fix === 'edition') return 'edition';
	if (fix === 'version') return 'copy';
	if (d.why === 'taken') return 'taken';
	if (noMatchKind(d.reason ?? '')) return 'nomatch';
	if (refusedOutside(d.reason ?? '')) return 'refused';
	return 'plain';
}

// A reason the server wrote, in the picked language. The server ends it with a full stop and the stored lines have none; a reason with no stored line stays as it came.
// A translated reason ends with the full stop the language's own sentences end with (taken from a stored line that ends a sentence), or none where the language uses none.
export function reasonWords(text: string): string {
	const bare = text.replace(/[.;]\s*$/, '');
	const said = serverWords(bare);
	if (said === bare) return text;
	const stop = /\.\s*$/.test(text) && !/[.。।!?！？:：]$/.test(said) ? (t('server.metadata.the-metadata-server-is-slow-right').match(/[.。।]$/)?.[0] ?? '') : '';
	return cap(said) + stop;
}

/** The few words the Downloads list shows for a row waiting on a decision, in place of the bare "Import blocked": what is wrong, so a person knows which fix fits before opening the row. */
export function shortWhy(d: D): string {
	const k = reasonKind(d);
	if (k === 'edition') return t('downloads.short.edition');
	if (k === 'copy') return t('downloads.short.copy');
	if (k === 'taken') return t('downloads.short.taken');
	if (k === 'nomatch') return t('downloads.short.noMatch');
	if (otherEpisodes(d.reason ?? '')) return t('downloads.short.otherEpisodes');
	const fix = decisionFix(d);
	if (fix === 'folder' || fix === 'again') return t('downloads.short.folder');
	switch (d.why) {
		case 'ran_out':
			return t('downloads.short.ranOut');
		case 'not_sent':
		case 'link_refused':
			return t('downloads.short.notSent');
		case 'not_replaced':
			return t('downloads.short.notReplaced');
	}
	return t('downloads.short.import');
}

// No file of the pack matched and the library already holds a copy of every episode or track it waits on that reaches good enough: keeping the
// library files leads, for the whole pack at once. A copy below good enough (no German audio, say) keeps today's lead, since the download is wanted.
export function packKeepsLibrary(items: (D & Pick<Decision, 'has_copy'> & { copy_good_enough?: boolean })[]): boolean {
	const [a] = items;
	return !!a && items.every((d) => d.has_copy && d.copy_good_enough && d.download_id === a.download_id && !!noMatchKind(d.reason ?? ''));
}

// The pack holds only episodes it was not grabbed for (importer/other_episodes_only.go): a "S03" pack with E01-E13, grabbed for E14-E19.
const otherEpisodes = (r: string) => /^\s*the download holds only other episodes\b/i.test(r);

// Every episode of the pack waits on that line: turning the pack down and searching again leads, since matching by hand finds nothing wanted.
export function packTurnsDown(items: (D & Pick<Decision, 'release_id'>)[]): boolean {
	const [a] = items;
	return !!a?.release_id && items.every((d) => d.download_id === a.download_id && otherEpisodes(d.reason ?? ''));
}

type Row = Parameters<typeof showsReview>[0] & { decide_why?: string; label?: string };

/** Fork: a row waiting on a decision says why it waits (decide_why), and a finished row with a decision reads as Review, like upstream's showsReview. */
export function withDecideWhy<R extends Row>(r: R, ds: D[] | undefined, review: string): R {
	if (!ds || r.active) return r;
	if (r.phase === 'needs_a_decision') return { ...r, decide_why: shortWhy(ds[0]) };
	return showsReview(r, true) ? { ...r, decide_why: shortWhy(ds[0]), phase: 'needs_a_decision', label: review } : r;
}
