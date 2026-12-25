import type {Row} from "./rows";

// The query string is edited as text, not through URLSearchParams, so that
// {{variables}} are never percent-encoded.

export function paramsFromUrl(url: string, previous: Row[]): Row[] {
    const query = url.split('?').slice(1).join('?');
    const known = new Map(previous.filter((r) => r.description).map((r) => [r.key, r.description]));
    const enabled = query.split('&').filter(Boolean).map((pair) => {
        const [key, ...rest] = pair.split('=');
        return {on: true, key, value: rest.join('='), description: known.get(key)};
    });
    // rows switched off are not in the URL, so carry them over
    return [...enabled, ...previous.filter((r) => !r.on && (r.key || r.value))];
}

export function urlWithParams(url: string, rows: Row[]): string {
    const query = rows.filter((r) => r.on && (r.key || r.value))
        .map((r) => (r.value ? `${r.key}=${r.value}` : r.key))
        .join('&');
    const base = url.split('?')[0];
    return query ? `${base}?${query}` : base;
}

export type UrlPart = {text: string; kind: 'plain' | 'variable' | 'value'};

/** Splits a URL so {{variables}} and query values can be coloured. */
export function urlParts(url: string): UrlPart[] {
    return url.split(/(\{\{[^{}]*\}\}|=[^&{}]+)/).filter(Boolean).flatMap((text): UrlPart[] => {
        if (text.startsWith('{{')) return [{text, kind: 'variable'}];
        if (text.startsWith('=') && url.includes('?')) return [{text: '=', kind: 'plain'}, {text: text.slice(1), kind: 'value'}];
        return [{text, kind: 'plain'}];
    });
}

/** The parts before and after a place in the URL, for something to be drawn between them. */
export function splitParts(parts: UrlPart[], at: number): [UrlPart[], UrlPart[]] {
    const before: UrlPart[] = [];
    const after: UrlPart[] = [];
    let start = 0;
    for (const part of parts) {
        const end = start + part.text.length;
        if (end <= at) before.push(part);
        else if (start >= at) after.push(part);
        else {
            // half of a {{variable}} names nothing, so it is drawn plain
            const kind = part.kind === 'variable' ? 'plain' : part.kind;
            before.push({text: part.text.slice(0, at - start), kind});
            after.push({text: part.text.slice(at - start), kind});
        }
        start = end;
    }
    return [before, after];
}

const NAMED_PARTS = 3;
const ID_PART = '{id}';
// "api" and versions such as v1 or v2.1 say nothing about what a request does.
const FILLER = /^(api|v\d+(\.\d+)*)$/i;
// A number, a UUID, a ULID, or a long run of hex such as a MongoDB id.
const ID = /^(\d+|[\da-f]{8}(-[\da-f]{4}){3}-[\da-f]{12}|[0-7][\da-hjkmnp-tv-z]{25}|[\da-f]{24,})$/i;

/**
 * The first parts of an address's path, to name a request by: without the
 * scheme, the host or the query. Filler is skipped, unless there is nothing
 * else, and ids are written as {id}.
 */
export function urlName(url: string): string {
    const address = url.trim().replace(/^[a-z][a-z0-9+.-]*:\/\//i, '').split(/[?#]/)[0];
    const [, ...path] = address.split('/'); // the first is the host
    const parts = path.filter(Boolean);
    const telling = parts.filter((part) => !FILLER.test(part));
    return (telling.length ? telling : parts).slice(0, NAMED_PARTS).map((part) => (ID.test(part) ? ID_PART : part)).join('/');
}

/**
 * The scheme and server of an address, as written, {{variables}} and a sign-in
 * before an @ included. Two addresses with the same one are sent to the same place.
 */
export const serverOf = (url: string) => /^([a-z][a-z0-9+.-]*:\/\/)?[^/?#\\]*/i.exec(url.trim())![0];

/** A query with something in it, not just the "?". */
export const hasQuery = (url: string) => /\?[^#]/.test(url.split('#')[0]);

/** A URL without its scheme and host, for a narrow list. One with no path is shown whole. */
export function urlPath(url: string): string {
    const address = url.trim().replace(/^[a-z][a-z0-9+.-]*:\/\//i, '');
    const slash = address.indexOf('/');
    return slash < 0 || slash === address.length - 1 ? address : address.slice(slash);
}
