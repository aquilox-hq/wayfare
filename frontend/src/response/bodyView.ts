// What a response's body pane shows, worked out from the response, the view
// picked and what is read of the body. Plain functions, no Solid: the pane and
// the full-screen view both read them, and they are tested on their own.
import {Kind} from "../../bindings/wayfare/internal/core/bodytools";
import type {Response as HttpResponse} from "../../bindings/wayfare/internal/core/engine";
import {Form} from "../../bindings/wayfare/internal/services/bodies";
import type {CodeLanguage} from "../design-system";
import {formatSize} from "../lib/format";
import {CONTENT_TYPE, isJsonType, type Pretty, prettify} from "../lib/pretty";

/** The ways a body can be shown: indented, as the server sent it, drawn as a page, or its bytes in hex. */
export enum View {
    Pretty = 'Pretty',
    Raw = 'Raw',
    Preview = 'Preview',
    Hex = 'Hex',
}

/** A form a body is read in from Go: Go's `Form`, without its empty zero value. */
export type BodyForm = Exclude<Form, Form.$zero>;

/**
 * The most of a body each form is read to, in bytes of the body. CodeMirror
 * draws only the lines in view, so it holds 32 MB of text; a hex dump takes
 * almost five characters a byte, so 8 MB of it is about 41 MB of text and
 * 80 MB of memory. Past these, the body is saved to be read elsewhere, and
 * search and filter, which Go runs on the whole of it, still cover the rest.
 */
export const LIMIT: Record<BodyForm, number> = {
    [Form.FormRaw]: 32 << 20,
    [Form.FormPretty]: 32 << 20,
    [Form.FormHex]: 8 << 20,
};

/** What is read of a body in one form, from its start: `next` is where reading stopped, `size` the whole. */
export type Pages = {text: string; next: number; size: number};

/** What the screen has read of one kept body. */
export type Read = {
    [Form.FormRaw]?: Pages;
    [Form.FormPretty]?: Pages;
    [Form.FormHex]?: Pages;
    /** The form being read now, if one is. */
    loading?: BodyForm;
    /** Why the last read of a form failed. */
    errors?: Partial<Record<BodyForm, string>>;
};

/** The Content-Type without its parameters, such as the charset. */
export const mediaType = (response: Partial<Pick<HttpResponse, 'headers'>>) =>
    response.headers?.find((h) => h.key === CONTENT_TYPE)?.value.split(';')[0].trim() ?? '';

export const isJson = (response: HttpResponse) => isJsonType(mediaType(response));

/** A picture or a PDF, which is drawn rather than read. */
export const isDrawn = (response: HttpResponse) => response.kind === Kind.KindImage || response.kind === Kind.KindPDF;

/**
 * The views a response offers; the first is the one it opens in. A picture or
 * a PDF opens drawn, and other data in hex: their text is unreadable. Hex is
 * read from the kept body, so a body not kept, such as a run's, has none.
 */
export function viewsOf(response: HttpResponse): View[] {
    const hex = response.bodyId ? [View.Hex] : [];
    if (isDrawn(response)) return [View.Preview, ...hex];
    if (response.kind === Kind.KindBinary) return [...hex, View.Raw];
    return mediaType(response).includes('html') ? [View.Pretty, View.Raw, View.Preview] : [View.Pretty, View.Raw];
}

/** The response holds only the start of its body; the rest is read from Go. */
const holdsStart = (response: HttpResponse) => response.shown < response.size;

/**
 * JSON longer than what the response holds is indented by Go, as a copy: the
 * start alone is not valid JSON, and the whole may be too big to indent here.
 * Any other type is indented here (markup of 30 MB takes under half a second).
 */
export const indentedByGo = (response: HttpResponse) => holdsStart(response) && !!response.bodyId && isJson(response);

/** The form of the body a view reads from Go, or none: a drawing, or a body not kept. */
export function formOf(view: View, response: HttpResponse): BodyForm | undefined {
    if (!response.bodyId || !holdsStart(response) && view !== View.Hex) return undefined;
    switch (view) {
        case View.Hex:
            return Form.FormHex;
        case View.Pretty:
            return indentedByGo(response) ? Form.FormPretty : Form.FormRaw;
        case View.Preview:
            return isDrawn(response) ? undefined : Form.FormRaw;
        default:
            return Form.FormRaw;
    }
}

/** The body as it was sent, as far as it is read: at first, what the response holds. */
export const rawText = (response: HttpResponse, read: Read) => read.raw?.text ?? response.body;

/** The body indented here, for Pretty of a type Go does not indent; undefined if it has no better layout. */
export const prettyHere = (response: HttpResponse, read: Read): Pretty | undefined =>
    prettify(rawText(response, read), mediaType(response));

/** What the editor is given, and how it is read. */
export type Shown = {
    text: string;
    language: CodeLanguage;
    /** Part of the body is not shown: not read yet, or past the limit. */
    partial: boolean;
};

/**
 * What the editor shows for a view. `here` is `prettyHere`, worked out by the
 * caller only for Pretty, as indenting is the slow part. A filter's result
 * stands in for the body until it is cleared.
 */
export function shownBody(view: View, response: HttpResponse, read: Read, filtered?: string, here?: Pretty): Shown {
    if (filtered !== undefined) return {text: filtered, language: 'json', partial: false};
    const raw: Shown = {
        text: rawText(response, read),
        language: 'text',
        partial: (read.raw?.next ?? response.shown) < response.size,
    };
    switch (view) {
        case View.Hex: {
            const hex = read.hex;
            return {text: hex?.text ?? '', language: 'text', partial: (hex?.next ?? 0) < response.size};
        }
        case View.Pretty: {
            if (formOf(view, response) === Form.FormPretty) {
                const copy = read.pretty;
                // until Go's copy is ready, the body as it was sent, coloured as JSON
                if (!copy) return {...raw, language: 'json'};
                return {text: copy.text, language: 'json', partial: copy.next < copy.size};
            }
            if (here) return {text: here.text, language: here.language, partial: raw.partial};
            // a JSON type is coloured even when a mistake keeps it from being indented
            return {...raw, language: isJson(response) ? 'json' : 'text'};
        }
        case View.Preview:
            return {...raw, partial: isDrawn(response) ? false : raw.partial};
        default:
            return raw;
    }
}

/**
 * What the find box says when it searches only part of the body, so that "No
 * results" is not taken for all of it; "" when it searches the whole.
 */
export function searchNote(view: View, response: HttpResponse, read: Read, shown: Shown): string {
    if (!shown.partial) return '';
    const form = formOf(view, response);
    if (form && read.loading === form) return 'Searching what is read so far.';
    const readTo = form ? read[form]?.next ?? (form === Form.FormHex ? 0 : response.shown) : response.shown;
    if (!readTo) return '';
    return `Searches the first ${formatSize(readTo)}, which is what is shown. Save the body to search the rest.`;
}
