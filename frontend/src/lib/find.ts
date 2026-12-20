// Finding a text in a response's body, as far as it is read. The text can be
// many megabytes on one line, so nothing here copies it, and nothing scans
// further than it must for each hit.

/** The most hits a search gives. */
export const MAX_MATCHES = 1000;

/** How many characters of its line a hit shows on each side. */
const AROUND = 40;

/** One place a search found: `at` in UTF-16 units of the text, its line from 1, and the hit in its line. */
export type Hit = {at: number; line: number; text: string};

/** A search's hits, and whether there are more than it gives. */
export type Hits = {hits: Hit[]; more: boolean};

/** Finds `query` in `text`, ignoring case, up to `limit` places. */
export function findIn(text: string, query: string, limit = MAX_MATCHES): Hits {
    const hits: Hit[] = [];
    if (!query) return {hits, more: false};
    // A regular expression ignores case without a lowered copy of the text.
    const wanted = new RegExp(query.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'), 'gi');
    let line = 1;
    // kept from one hit to the next, so that each newline is looked for once
    let newline = text.indexOf('\n');
    for (let found = wanted.exec(text); found; found = wanted.exec(text)) {
        if (hits.length === limit) return {hits, more: true};
        const at = found.index;
        while (newline >= 0 && newline < at) {
            line++;
            newline = text.indexOf('\n', newline + 1);
        }
        hits.push({at, line, text: around(text, at, query.length)});
        wanted.lastIndex = at + 1; // hits may overlap
    }
    return {hits, more: false};
}

/** The hit with some of its line on each side. */
function around(text: string, at: number, length: number): string {
    // only this much is looked through, however long the line is
    const before = text.slice(Math.max(0, at - AROUND), at);
    const after = text.slice(at, at + length + AROUND);
    const end = after.indexOf('\n');
    return (before.slice(before.lastIndexOf('\n') + 1) + (end < 0 ? after : after.slice(0, end))).replaceAll('\r', '');
}
