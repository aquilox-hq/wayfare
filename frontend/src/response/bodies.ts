// The whole bodies of the open tabs' responses, which Go keeps in files while
// they are on screen (performance plan, D1). A response holds the first 1.5 MB
// of its body; when the body is shown, the rest is read from Go by itself, up
// to what the screen holds (LIMIT). A body is read in one of three forms, its
// sources: as it was sent, as Go's indented copy of a JSON body, or as hex.
import {createEffect, createRoot, createStore} from "solid-js";
import {BodyService, type Found, type Page} from "../../bindings/wayfare/internal/services/bodies";
import type {Response as HttpResponse} from "../../bindings/wayfare/internal/core/engine";
import {failedWith} from "../lib/errors";
import {state} from "../request/store";
import {LIMIT, type Pages, type Read, Source} from "./bodyView";

const [read, setRead] = createStore<Record<string, Read>>({});

/** What the screen has read of a response's body. */
export const readOf = (response: HttpResponse): Read => (response.bodyId ? read[response.bodyId] ?? {} : {});

const change = (id: string, edit: (r: Read) => void) =>
    setRead((all) => {
        all[id] ??= {};
        edit(all[id]);
    });

/** Where the app serves a body that is drawn as it is (bodies.Route in Go). */
const ROUTE = '/bodies/';

/** The address of a response's whole body, if it is kept. */
export const bodySource = (response: HttpResponse) => (response.bodyId ? `${ROUTE}${response.bodyId}` : undefined);

/** The reads going on, by body and form, so that asking again waits for the same one. */
const reading = new Map<string, Promise<void>>();

/**
 * Reads a body in one form, up to its LIMIT, unless that is done: the raw text
 * from where the response's own first part ends, the indented copy (made
 * first) and the hex dump from the start. The pages are joined once, at the
 * end: adding each to the growing text would copy all of it again every time.
 * A failure is kept in `errors`, for the screen to say and to try again.
 */
export function readAll(response: HttpResponse, source: Source): Promise<void> {
    const id = response.bodyId;
    if (!id) return Promise.resolve();
    const key = `${id}:${source}`;
    const going = reading.get(key);
    if (going) return going;
    const done = readOf(response)[source];
    if (done && done.next >= Math.min(done.size, LIMIT[source])) return Promise.resolve();

    // Once the body is let go of (its entry gone), what a read finds is dropped,
    // not written back, which would bring the entry back.
    const update = (edit: (r: Read) => void) => { if (id in read) change(id, edit); };
    const work = (async () => {
        change(id, (r) => {
            r.loading = source;
            if (r.errors) delete r.errors[source];
        });
        try {
            let from: Pages;
            let of = id;
            let page: (id: string, offset: number) => Promise<Page> = BodyService.Page;
            if (source === Source.Raw) {
                from = readOf(response).raw ?? {text: response.body, next: response.shown, size: response.size};
            } else if (source === Source.Hex) {
                from = readOf(response).hex ?? {text: '', next: 0, size: response.size};
                page = BodyService.Hex;
            } else {
                of = readOf(response).prettyId ?? (await BodyService.Pretty(id)).id;
                // the response went while Go worked: its copy goes too
                if (!(id in read)) {
                    void BodyService.Release(of);
                    return;
                }
                update((r) => { r.prettyId = of; });
                from = readOf(response).pretty ?? {text: '', next: 0, size: Number.POSITIVE_INFINITY};
            }
            const pieces = [from.text];
            let {next, size} = from;
            while (next < Math.min(size, LIMIT[source])) {
                const got = await page(of, next);
                pieces.push(got.text);
                size = got.size;
                // a page that reads nothing is the end, whatever the size said
                if (got.next <= next) break;
                next = got.next;
            }
            const pages = {text: pieces.join(''), next, size};
            update((r) => { r[source] = pages; });
        } catch (error) {
            const what = source === Source.Pretty ? 'Could not indent the body.' : 'Could not read the body.';
            update((r) => {
                r.errors ??= {};
                r.errors[source] = failedWith(what, error);
            });
        } finally {
            update((r) => { r.loading = undefined; });
            reading.delete(key);
        }
    })();
    reading.set(key, work);
    return work;
}

/** The id Go keeps a form of the body under: the body's own, or its indented copy's. */
const idOf = (response: HttpResponse, source: Source) => (source === Source.Pretty ? readOf(response).prettyId : response.bodyId);

/** Finds a text in the whole body, as it was sent or as Go's indented copy. A new search cancels the one before. */
let searching: ReturnType<typeof BodyService.Search> | undefined;
export function searchBody(response: HttpResponse, source: Source, query: string): Promise<Found> {
    searching?.cancel();
    const id = idOf(response, source);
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
            const copy = read[id]?.prettyId;
            if (copy) void BodyService.Release(copy);
            setRead((all) => { delete all[id]; });
        }
    },
));
