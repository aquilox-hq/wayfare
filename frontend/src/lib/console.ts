// What the console lists. Each send Go reports becomes rows in the order they
// happened (its Before script's lines, the request, its Tests script's lines),
// which a filter narrows; a request and its answer are laid out as HTTP text.
import type {Header, Hop} from "../../bindings/wayfare/internal/core/engine";
import {Level} from "../../bindings/wayfare/internal/core/script";
import type {ConsoleEntry} from "../../bindings/wayfare/internal/services/requests";
import {formatSize} from "./format";
import {CONTENT_TYPE} from "./pretty";

/** The most sends the console holds; the oldest goes as one more comes. */
export const MAX_ENTRIES = 500;

/** A send the console holds: what Go reported, and a number it is known by. */
export type Entry = ConsoleEntry & {id: number};

/** Which rows the console shows. */
export enum ConsoleFilter {
    All = 'All',
    Requests = 'Requests',
    Logs = 'Logs',
    Errors = 'Errors',
}

/**
 * The levels of a script's line that are coloured as well as named: warnings
 * and errors. The others stay quiet. Both the console and the Tests tab use it.
 */
export const LEVEL_TONES: Partial<Record<Level, 'warning' | 'danger'>> = {
    [Level.LevelWarn]: 'warning',
    [Level.LevelError]: 'danger',
};

/** The script a line came from, as a row names it. */
export enum Script {
    Before = 'Before',
    Tests = 'Tests',
}

export enum RowKind {
    Request = 'request',
    Log = 'log',
    ScriptError = 'scriptError',
}

export type ConsoleRow =
    | {kind: RowKind.Request; key: string; entry: Entry}
    | {kind: RowKind.Log; key: string; entry: Entry; script: Script; level: Level; text: string}
    | {kind: RowKind.ScriptError; key: string; entry: Entry; script: Script; text: string};

/** The list with one more send at its end, keeping only the newest `max`. */
export function appendEntry(list: Entry[], entry: Entry, max: number): Entry[] {
    const kept = list.length >= max ? list.slice(list.length - max + 1) : list;
    return [...kept, entry];
}

/**
 * A send's rows, in the order they happened. A Before script that fails stops
 * the send, and Go reports its error as the send's failure, which the request
 * row shows; only the Tests script's error needs a row of its own.
 */
export function rowsOf(entry: Entry): ConsoleRow[] {
    const logs = (script: Script, lines: ConsoleEntry['pre']): ConsoleRow[] =>
        (lines ?? []).map((log, i) => ({kind: RowKind.Log, key: `${entry.id}:${script}:${i}`, entry, script, level: log.level, text: log.text}));
    const rows: ConsoleRow[] = [
        ...logs(Script.Before, entry.pre),
        {kind: RowKind.Request, key: `${entry.id}:request`, entry},
        ...logs(Script.Tests, entry.tests),
    ];
    if (entry.testsError) {
        rows.push({kind: RowKind.ScriptError, key: `${entry.id}:${Script.Tests}:error`, entry, script: Script.Tests, text: entry.testsError});
    }
    return rows;
}

/** Whether a row says something went wrong: a send that failed, a script's error, or a console.error line. */
export function isError(row: ConsoleRow): boolean {
    switch (row.kind) {
        case RowKind.Request: return !!row.entry.response.failure;
        case RowKind.ScriptError: return true;
        case RowKind.Log: return row.level === Level.LevelError;
    }
}

// what Go calls an agent that does not say its name (activity.go)
const UNNAMED_AGENT = 'an agent';

/** Who sent a request, for its row: an agent, by its name if it gave one. Empty for the user. */
export function sentBy(agent: string): string {
    if (!agent) return '';
    return agent === UNNAMED_AGENT ? 'Sent via MCP' : `Sent by ${agent}`;
}

/** The words of a row that a filter's text is looked for in. */
function wordsOf(row: ConsoleRow): string {
    if (row.kind !== RowKind.Request) return row.text;
    const {method, url, response, agent} = row.entry;
    return `${sentBy(agent)} ${method} ${url} ${response.failure?.title ?? response.line}`;
}

/** Whether a row is shown under a filter and its text, which is looked for in any case. */
export function keeps(row: ConsoleRow, filter: ConsoleFilter, text: string): boolean {
    const shown = filter === ConsoleFilter.All
        || (filter === ConsoleFilter.Requests && row.kind === RowKind.Request)
        || (filter === ConsoleFilter.Logs && row.kind !== RowKind.Request)
        || (filter === ConsoleFilter.Errors && isError(row));
    const needle = text.trim().toLowerCase();
    return shown && (!needle || wordsOf(row).toLowerCase().includes(needle));
}

/**
 * An HTTP message in its parts, so a screen can set each apart: its first line
 * (the request line, or the status line), its headers, and its body.
 */
export type Message = {line: string; headers: Header[]; body: string};

/** A request as it went on the wire: its line, the headers as written, and the body. Go sends no headers as null. */
const requestOf = (hop: Hop, body: string): Message => ({line: `${hop.method} ${hop.url}`, headers: hop.sent ?? [], body});

/** An answer: its status line, its headers, and the body. */
const responseOf = (hop: Hop, body: string): Message => ({line: `${hop.protocol} ${hop.line}`, headers: hop.headers ?? [], body});

/** A message as HTTP text, as it is copied: its line, its headers, then a blank line and the body if there is one. */
export const messageText = (m: Message) =>
    [m.line, ...m.headers.map((h) => `${h.key}: ${h.value}`), ...(m.body ? ['', m.body] : [])].join('\n');

/**
 * The type a message names for its body, without parameters such as the
 * charset; its header's name in any case, as HTTP/2 writes it in lower case.
 */
export const bodyType = (m: Message) =>
    m.headers.find((h) => h.key.toLowerCase() === CONTENT_TYPE.toLowerCase())?.value.split(';')[0].trim().toLowerCase() ?? '';

const pad = (n: number, width = 2) => String(n).padStart(width, '0');

/**
 * When a send started, as a log shows it: local time on a 24-hour clock, to the
 * millisecond, such as 14:02:11.204. It is the same length in every locale, so
 * its column never wraps, and the milliseconds order sends made close together.
 */
export function logTime(at: number): string {
    const d = new Date(at);
    return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}.${pad(d.getMilliseconds(), 3)}`;
}

/** The length of a text in UTF-8 bytes, as Go counts it. */
export const byteLength = (text: string) => new TextEncoder().encode(text).length;

/** Whether a text is only the start of something `size` bytes long. */
export const isCut = (text: string, size: number) => byteLength(text) < size;

/** What is said under a body that is only its start. */
export const cutNote = (shown: number, size: number) => `Only the first ${formatSize(shown)} of ${formatSize(size)} of the body is shown.`;

/** A request and, if one came, its answer. */
export type Exchange = {request: Message; response?: Message};

/**
 * Each request that went on the wire and its answer. The body went
 * with the first request; the last answer is the response, so it holds the body.
 * A redirect's answers carry none worth showing. A send that failed may end in a
 * request with no answer; one that failed before anything went (its Before
 * script, a variable with no value) has no hops, so it shows the request it
 * would have sent, from its method, address and body.
 */
export function exchanges(entry: Entry): Exchange[] {
    const hops = entry.response.hops ?? [];
    if (!hops.length) return [{request: {line: `${entry.method} ${entry.url}`, headers: [], body: entry.body}}];
    return hops.map((hop, i) => ({
        request: requestOf(hop, i === 0 ? entry.body : ''),
        response: hop.status ? responseOf(hop, i === hops.length - 1 ? entry.response.body : '') : undefined,
    }));
}
