import {raised} from "./format";

/**
 * The words of an error, to show the user. A call to Go rejects with an Error
 * whose message is Go's; anything else thrown is shown as it is.
 */
export const errorText = (error: unknown) => (error instanceof Error ? error.message : String(error));

/**
 * An error as a sentence: Go's errors start in lower case and end without a full
 * stop, as Go's style asks, so the first letter is raised and the stop added.
 * One that already ends a sentence keeps its own mark.
 */
export function errorSentence(error: unknown): string {
    const text = errorText(error).trim();
    if (!text) return '';
    const sentence = raised(text);
    return /[.!?]$/.test(sentence) ? sentence : `${sentence}.`;
}

/** What could not be done, then why, as two sentences: "Could not save. The disk is full." */
export const failedWith = (what: string, error: unknown) => `${what} ${errorSentence(error)}`.trim();
