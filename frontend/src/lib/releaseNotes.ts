// The release notes of a version, read from their Markdown (.github/release-notes.md) for
// the app to show: the title, and what is new. Only what those notes use is understood, and
// the rest stays as it was written.
import {RELEASES} from "./links";

/** A stretch of text that looks the same. */
export type Piece = {text: string; bold?: boolean; code?: boolean; url?: string};

/** One new thing: `title` is the sentence in bold that it starts with, if there is one. */
export type NewThing = {title?: string; text: Piece[]};

export type ReleaseNotes = {title: string; heading: string; news: NewThing[]};

// GitHub shows the notes on a page of this depth, which their relative links start from
const PAGE = `${RELEASES}/tag/v`;

const MARKED = /\*\*(.+?)\*\*|`([^`]+)`|\[([^\]]+)\]\(([^)\s]+)\)/g;

/** The address of a link in the notes, if it leads to a web page. */
function webAddress(link: string) {
    if (!URL.canParse(link, PAGE)) return undefined;
    const url = new URL(link, PAGE);
    return url.protocol === 'https:' ? url.href : undefined;
}

function pieces(line: string): Piece[] {
    const found: Piece[] = [];
    let from = 0;
    for (const match of line.matchAll(MARKED)) {
        const [whole, bold, code, label, link] = match;
        if (match.index > from) found.push({text: line.slice(from, match.index)});
        if (bold) found.push({text: bold, bold: true});
        else if (code) found.push({text: code, code: true});
        else found.push({text: label, url: webAddress(link)});
        from = match.index + whole.length;
    }
    if (from < line.length) found.push({text: line.slice(from)});
    return found;
}

function newThing(line: string): NewThing {
    // a bold sentence is a title; bold words that a sentence goes on from stay in it
    const [, title, rest] = /^\*\*([^*]+\.)\*\*\s*(.*)$/.exec(line) ?? [];
    return title ? {title, text: pieces(rest)} : {text: pieces(line)};
}

/** The title, and the list under "New since …"; each is empty if the notes have none. */
export function readNotes(markdown: string): ReleaseNotes {
    const lines = markdown.split(/\r?\n/);
    const title = /^# (.+)$/.exec(lines.find((line) => line.trim()) ?? '')?.[1].trim() ?? '';
    const start = lines.findIndex((line) => line.startsWith('## New since '));
    if (start < 0) return {title, heading: '', news: []};
    const after = lines.slice(start + 1);
    const end = after.findIndex((line) => line.startsWith('## '));
    const news = (end < 0 ? after : after.slice(0, end)).filter((line) => line.startsWith('- ')).map((line) => newThing(line.slice(2).trim()));
    return {title, heading: lines[start].slice(3).trim(), news};
}
