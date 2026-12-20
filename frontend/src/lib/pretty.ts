// What Pretty makes of a response body, by its media type.
import {formatJson} from "./json";
import {formatMarkup} from "./markup";

/** The header that names a body's type. */
export const CONTENT_TYPE = 'Content-Type';

export type Pretty = {text: string; language: 'json' | 'markup' | 'text'};

const LINES = /ndjson|jsonl|json-?lines/;
const FORM = 'application/x-www-form-urlencoded';

/** One JSON value, as opposed to one on every line. */
/**
 * How a body is drawn as it is, if it is: a picture or a PDF. SVG can hold a
 * script, so it is shown as text. Go serves only these (bodies.Shown).
 */
export function previewKind(type: string): 'image' | 'pdf' | undefined {
    if (type === 'application/pdf') return 'pdf';
    if (type.startsWith('image/') && type !== 'image/svg+xml') return 'image';
    return undefined;
}

export const isJsonType = (type: string) => type.includes('json') && !LINES.test(type);

const asJson = (source: string) => {
    const {text, problem} = formatJson(source);
    return problem ? undefined : text;
};

// A comment, a string, a bracket, a mark that ends something, or a run of the rest.
const CSS = /\/\*[\s\S]*?(?:\*\/|$)|"(?:[^"\\\n]|\\[\s\S])*"?|'(?:[^'\\\n]|\\[\s\S])*'?|[(){};]|\/|[^"'(){};/]+/g;

/** One rule or declaration to a line. Only white space and the space after a colon change. */
export function formatCss(source: string): string {
    const lines: string[] = [];
    let part = '';
    let depth = 0;
    let brackets = 0; // inside them a ; or a brace ends nothing, as in url(data:…;base64,…)

    const add = (text: string) => lines.push('  '.repeat(Math.min(depth, 60)) + text);
    const end = (mark: string) => {
        const text = part.trim().replace(/\s*\n\s*/g, ' ');
        part = '';
        if (mark === '{') add(text ? `${text} {` : '{');
        else if (text) add((depth ? text.replace(/^([-\w]+)\s*:\s*/, '$1: ') : text) + mark);
    };

    for (const [token] of source.matchAll(CSS)) {
        if (token === '(') brackets++;
        else if (token === ')') brackets = Math.max(0, brackets - 1);

        if (brackets) part += token;
        else if (token === '{') {
            end('{');
            depth++;
        } else if (token === ';') end(';');
        else if (token === '}') {
            end('');
            depth = Math.max(0, depth - 1);
            add('}');
        } else if (token.startsWith('/*') && !part.trim()) add(token);
        else part += token;
    }
    end('');
    return lines.join('\n');
}

/** The body laid out to be read, or nothing if there is no better way to show it. */
export function prettify(body: string, type: string): Pretty | undefined {
    if (type.includes('html')) return {text: formatMarkup(body, 'html'), language: 'markup'};
    if (type.includes('xml')) return {text: formatMarkup(body, 'xml'), language: 'markup'};
    if (type.includes('css')) return {text: formatCss(body), language: 'text'};
    if (type === FORM) {
        const fields = [...new URLSearchParams(body)].map(([key, value]) => `${key}=${value}`);
        return {text: fields.join('\n'), language: 'text'};
    }
    if (LINES.test(type)) {
        const values = body.split('\n').filter((line) => line.trim()).map(asJson);
        return values.every((value) => value !== undefined) ? {text: values.join('\n'), language: 'json'} : undefined;
    }
    // JSON, whatever type the server called it
    if (!isJsonType(type) && !/^\s*[{[]/.test(body)) return undefined;
    const text = asJson(body);
    return text === undefined ? undefined : {text, language: 'json'};
}
