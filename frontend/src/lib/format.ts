export const formatTime = (ms: number) =>
    ms >= 1000 ? `${(ms / 1000).toFixed(2)} s` : `${ms < 10 ? ms.toFixed(1) : Math.round(ms)} ms`;

/** A part of a send, in whole milliseconds so that a column of them lines up. */
export const formatPhase = (ms: number) =>
    ms < 1 ? '<1 ms' : ms < 1000 ? `${Math.round(ms)} ms` : formatTime(ms);

export function formatSize(bytes: number) {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
}

/** A time limit in seconds, as it is offered and shown. */
export const formatLimit = (seconds: number) =>
    seconds === 0 ? 'No limit' : seconds % 60 === 0 ? `${seconds / 60} min` : `${seconds} s`;

/** The colour a status goes with; the number or the line is always shown too. */
export const statusVariant = (status: number) =>
    status >= 500 ? 'danger' : status >= 400 ? 'warning' : status >= 200 && status < 300 ? 'success' : 'info';

/** The day of a moment, as a heading. */
export function dayOf(at: number, now = Date.now()) {
    const day = new Date(at);
    const yesterday = new Date(now);
    yesterday.setDate(yesterday.getDate() - 1);
    if (day.toDateString() === new Date(now).toDateString()) return 'Today';
    if (day.toDateString() === yesterday.toDateString()) return 'Yesterday';
    return day.toLocaleDateString(undefined, {day: 'numeric', month: 'short', year: 'numeric'});
}

/** A count and its noun: "1 request", "3 requests". */
export const plural = (count: number, one: string) => `${count} ${one}${count === 1 ? '' : 's'}`;

/** The time of day of a moment, to the minute, or to the second if asked. */
export const clock = (at: number, seconds = false) =>
    new Date(at).toLocaleTimeString([], seconds ? {hour: '2-digit', minute: '2-digit', second: '2-digit'} : {hour: '2-digit', minute: '2-digit'});

const MINUTE = 60_000;
const HOUR = 60 * MINUTE;

/** How long ago a moment was, to end a sentence: "just now", "5 min ago", "yesterday", "on 3 Dec 2026". */
export function ago(at: number, now = Date.now()) {
    const past = now - at;
    if (past < MINUTE) return 'just now'; // a moment ahead of now is one that came since now was read
    if (past < HOUR) return `${Math.floor(past / MINUTE)} min ago`;
    const day = dayOf(at, now);
    if (day === 'Today') return `${Math.floor(past / HOUR)} h ago`;
    return day === 'Yesterday' ? 'yesterday' : `on ${day}`;
}

/** A text with a capital at its start, as it is to stand first. */
export const raised = (text: string) => text.charAt(0).toUpperCase() + text.slice(1);
