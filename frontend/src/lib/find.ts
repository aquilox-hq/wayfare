// Finding a text in a body: in Go for a body only partly on screen
// (BodyService.Search), or here for text that is all in memory, such as a
// small body or a filter's result. Both give their hits in this shape.

/** The most hits a search gives, as Go's bodies.MaxMatches. */
export const MAX_MATCHES = 1000;

/** How many characters of its line a hit shows on each side, as Go's bodytools. */
const AROUND = 40;

/** One place a search found: `at` in UTF-16 units of the text, its line from 1, and the hit in its line. */
export type Hit = {
    at: number;
    line: number;
    text: string;
    /** Where it ends in bytes of the body, for Go's hits: how far it must be read to show it. */
    end?: number;
};

/** A search's hits, and whether there are more than it gives. */
export type Hits = {hits: Hit[]; more: boolean};

/** Lowers A to Z only, as Go does, so that each character keeps its place. */
const asciiLower = (text: string) => text.replace(/[A-Z]/g, (c) => c.toLowerCase());

/** Finds `query` in `text`, ignoring the case of A to Z, up to `limit` places. */
export function findIn(text: string, query: string, limit = MAX_MATCHES): Hits {
    const hits: Hit[] = [];
    if (!query) return {hits, more: false};
    const lower = asciiLower(text);
    const want = asciiLower(query);
    let line = 1;
    let counted = 0;
    for (let at = lower.indexOf(want); at >= 0; at = lower.indexOf(want, at + 1)) {
        if (hits.length === limit) return {hits, more: true};
        for (let i = lower.indexOf('\n', counted); i >= 0 && i < at; i = lower.indexOf('\n', i + 1)) line++;
        counted = at;
        hits.push({at, line, text: around(text, at, want.length)});
    }
    return {hits, more: false};
}

/** The hit with some of its line on each side. */
function around(text: string, at: number, length: number): string {
    let start = Math.max(0, at - AROUND);
    const newline = text.lastIndexOf('\n', at - 1);
    if (newline >= start) start = newline + 1;
    let end = Math.min(text.length, at + length + AROUND);
    const next = text.indexOf('\n', at);
    if (next >= 0 && next < end) end = next;
    return text.slice(start, end).replaceAll('\r', '');
}
