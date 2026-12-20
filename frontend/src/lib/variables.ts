// Typing a {{variable}}: what is being typed at the caret, and what completes it.
import type {UrlPart} from "./url";

export const MAX_SUGGESTIONS = 3;

const CLOSE = '}}';

/** The part of a name typed after `{{` and before the caret; undefined if the caret is in no open variable. */
export function typedName(text: string, caret: number): string | undefined {
    return /\{\{\s*([^{}]*)$/.exec(text.slice(0, caret))?.[1];
}

/** The first names that start with what was typed, whatever the case. */
export function matchingNames(names: string[], typed: string): string[] {
    const start = typed.toLowerCase();
    return names.filter((name) => name.toLowerCase().startsWith(start)).slice(0, MAX_SUGGESTIONS);
}

/**
 * What to replace to finish the variable at the caret: the text from `from` to
 * `to` becomes `insert`. The whole name is written, so that it has its own case.
 * A name that is already closed is replaced to its `}}`, not written twice.
 */
export function completion(text: string, caret: number, name: string) {
    const from = caret - (typedName(text, caret) ?? '').length;
    const closed = /^[^{}]*\}\}/.exec(text.slice(caret));
    return {from, to: closed ? caret + closed[0].length : caret, insert: name + CLOSE};
}

/**
 * The grey text to show at the caret: what accepting `name` would add there.
 * None inside a longer name, as accepting would replace what follows the caret.
 */
export function ghostText(text: string, caret: number, name: string): string {
    const typed = typedName(text, caret);
    if (typed === undefined) return '';
    const rest = name.slice(typed.length);
    const replaced = text.slice(caret, completion(text, caret, name).to);
    if (replaced === '') return rest + CLOSE;
    return replaced === CLOSE ? rest : '';
}

/** Splits a text so its {{variables}} can be coloured, as the URL's are. */
export function variableParts(text: string): UrlPart[] {
    return text.split(/(\{\{[^{}]*\}\})/).filter(Boolean).map((part) => ({text: part, kind: /^\{\{[^{}]*\}\}$/.test(part) ? 'variable' : 'plain'}));
}

// Go has the same rule (storage.OnlyVariables), and applies it to what it writes.
const ONLY_VARIABLES = /^\s*((bearer|basic|token)\s+)?(\{\{[^{}]*\}\}\s*)+$/i;

/** A secret as it may be saved: itself if it only names variables, and else nothing. */
export const keptSecret = (value: string) => (ONLY_VARIABLES.test(value) ? value : '');
