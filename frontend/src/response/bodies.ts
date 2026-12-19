// The whole bodies of the open tabs' responses, which Go keeps in files while
// they are on screen (performance plan, D1). A response holds the first page of
// its body; more is read from Go a page at a time, and a JSON body is indented
// by Go, as a copy read in pages too.
import {createEffect, createRoot, createStore} from "solid-js";
import {BodyService, type Found, type Page} from "../../bindings/wayfare/internal/services/bodies";
import type {Response as HttpResponse} from "../../bindings/wayfare/internal/core/engine";
import {failedWith} from "../lib/errors";
import {state} from "../request/store";

/** Where the app serves a body that is drawn as it is (bodies.Route in Go). */
const ROUTE = '/bodies/';

/**
 * The most text an editor is given, in bytes of the body: CodeMirror slows
 * past a few megabytes. Past it, the body is saved to be read elsewhere.
 */
export const MAX_SHOWN = 8 << 20;

/** The address of a response's whole body, if it is kept. */
export const bodySource = (response: HttpResponse) => (response.bodyId ? `${ROUTE}${response.bodyId}` : undefined);

/** How many times Load more reads one page; the next time, Load all reads up to MAX_SHOWN. */
export const MORE_TIMES = 3;

/**
 * What is read of a body, from its start: `next` is where the next page starts,
 * and `loads` how many times the user asked for more.
 */
export type Pages = {text: string; next: number; size: number; loads: number};

/** What the screen has read of one kept body. */
type Read = {
    raw?: Pages;
    /** The indented copy, once Go has made it, and what is read of it. */
    pretty?: Pages & {id: string};
    /** Indenting failed, or a page could not be read. */
    error?: string;
    loading?: boolean;
};

const [read, setRead] = createStore<Record<string, Read>>({});

/** What the screen has read of a response's body. */
export const readOf = (response: HttpResponse): Read => (response.bodyId ? read[response.bodyId] ?? {} : {});

const change = (id: string, edit: (r: Read) => void) =>
    setRead((all) => {
        all[id] ??= {};
        edit(all[id]);
    });

/** Adds the next page to what is read. */
async function readPage(id: string, from: Pages | undefined): Promise<Pages> {
    const page: Page = await BodyService.Page(id, from?.next ?? 0);
    return {text: (from?.text ?? '') + page.text, next: page.next, size: page.size, loads: from?.loads ?? 0};
}

/** Reads one more page, or with `all`, pages up to the end or MAX_SHOWN. */
async function readMore(id: string, from: Pages | undefined, all: boolean): Promise<Pages> {
    let pages = await readPage(id, from);
    while (all && pages.next < Math.min(pages.size, MAX_SHOWN)) pages = await readPage(id, pages);
    return {...pages, loads: pages.loads + 1};
}

/** What a response holds of its body: its first page, read with it. */
const firstPage = (response: HttpResponse): Pages => ({text: response.body, next: response.shown, size: response.size, loads: 0});

/**
 * Reads more of a body as it is shown: as it was sent, after the part the
 * response holds, or its indented copy. One page, or with `all`, up to the end
 * or MAX_SHOWN.
 */
export async function loadMore(response: HttpResponse, indented: boolean, all: boolean) {
    const id = response.bodyId;
    const now = readOf(response);
    if (!id || now.loading || (indented && !now.pretty)) return;
    change(id, (r) => { r.loading = true; r.error = undefined; });
    try {
        if (indented && now.pretty) {
            const copy = now.pretty.id;
            const pages = await readMore(copy, now.pretty, all);
            change(id, (r) => { r.pretty = {...pages, id: copy}; });
        } else {
            const pages = await readMore(id, now.raw ?? firstPage(response), all);
            change(id, (r) => { r.raw = pages; });
        }
    } catch (error) {
        change(id, (r) => { r.error = failedWith('Could not read more of the body.', error); });
    } finally {
        change(id, (r) => { r.loading = false; });
    }
}

/**
 * Reads pages of the body as it is shown until they reach `end`, a byte of the
 * body (or of its indented copy), for a search's hit to be selected. Gives
 * false if that is past MAX_SHOWN, which the editor is never given.
 */
export async function loadUpTo(response: HttpResponse, indented: boolean, end: number): Promise<boolean> {
    if (end > MAX_SHOWN) return false;
    const id = response.bodyId;
    if (!id) return false;
    const pagesOf = () => (indented ? readOf(response).pretty : readOf(response).raw ?? firstPage(response));
    while ((pagesOf()?.next ?? 0) < end) {
        const before = pagesOf()?.next;
        await loadMore(response, indented, false);
        // read nothing new: it failed, and loadMore says why, or another read was going
        if (pagesOf()?.next === before) return false;
    }
    return true;
}

/** The id of the body as it is shown: as it was sent, or its indented copy. */
const shownId = (response: HttpResponse, indented: boolean) => (indented ? readOf(response).pretty?.id : response.bodyId);

/** Finds a text in the whole body as it is shown, in Go. A new search cancels the one before. */
let searching: ReturnType<typeof BodyService.Search> | undefined;
export function searchBody(response: HttpResponse, indented: boolean, query: string): Promise<Found> {
    searching?.cancel();
    const id = shownId(response, indented);
    if (!id || !query) return Promise.resolve({matches: [], more: false});
    searching = BodyService.Search(id, query);
    return searching;
}

/** The values a JSONPath picks in a JSON body, indented, from Go. A new filter cancels the one before. */
let filtering: ReturnType<typeof BodyService.Filter> | undefined;
export function filterBody(response: HttpResponse, path: string): Promise<string> {
    filtering?.cancel();
    if (!response.bodyId) return Promise.reject(new Error('this body was not kept, so it cannot be filtered'));
    filtering = BodyService.Filter(response.bodyId, path);
    return filtering;
}

/** Has Go indent a JSON body, and reads the first page of the copy. */
export async function indent(response: HttpResponse) {
    const id = response.bodyId;
    const now = readOf(response);
    if (!id || now.loading || now.pretty || now.error) return;
    change(id, (r) => { r.loading = true; });
    try {
        const made = await BodyService.Pretty(id);
        // released already if the response went while Go worked
        if (!response.bodyId || !(id in read)) {
            void BodyService.Release(made.id);
            return;
        }
        const pages = await readPage(made.id, undefined);
        change(id, (r) => { r.pretty = {...pages, id: made.id}; });
    } catch (error) {
        change(id, (r) => { r.error = failedWith('Could not indent the body.', error); });
    } finally {
        change(id, (r) => { r.loading = false; });
    }
}

/** Asks where to save the whole body, and writes it there. Gives the path, or "" if no file was chosen; throws if it failed. */
export const saveBody = (response: HttpResponse, name: string) => (response.bodyId ? BodyService.Save(response.bodyId, name) : Promise.resolve(''));

// A body is let go of as soon as no tab shows it: its response was replaced,
// or its tab closed. One watch over every tab catches each way that happens.
// What was read of it, and its indented copy, go with it.
createRoot(() => createEffect(
    () => new Set(state.open.flatMap((request) => (request.response?.bodyId ? [request.response.bodyId] : []))),
    (held, before) => {
        for (const id of before ?? []) {
            if (held.has(id)) continue;
            void BodyService.Release(id);
            const pretty = read[id]?.pretty;
            if (pretty) void BodyService.Release(pretty.id);
            setRead((all) => { delete all[id]; });
        }
    },
));
