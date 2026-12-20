// The whole bodies of the open tabs' responses, which Go keeps in files while
// they are on screen (performance plan, D1). A response holds the first 1.5 MB
// of its body; when the body is shown, the rest is read from Go by itself, up
// to what the screen holds (LIMIT). A body is read in one of three forms: as
// it was sent, as Go's indented copy of a JSON body, or as hex.
import {createEffect, createRoot, createStore} from "solid-js";
import {BodyService, Form} from "../../bindings/wayfare/internal/services/bodies";
import type {Response as HttpResponse} from "../../bindings/wayfare/internal/core/engine";
import {failedWith} from "../lib/errors";
import {state} from "../request/store";
import {type BodyForm, LIMIT, type Pages, type Read} from "./bodyView";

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

/** What is read of a form before its first page: for the body as sent, the part the response holds. */
const unread = (response: HttpResponse, form: BodyForm): Pages => {
    if (form === Form.FormRaw) return {text: response.body, next: response.shown, size: response.size};
    // the size of the indented copy is not known until its first page
    return {text: '', next: 0, size: form === Form.FormHex ? response.size : Number.POSITIVE_INFINITY};
};

/**
 * Reads a body in one form, up to its LIMIT, unless that is done. The pages are
 * joined once, at the end: adding each to the growing text would copy all of it
 * again every time. A failure is kept in `errors`, for the screen to say and to
 * try again.
 */
export function readAll(response: HttpResponse, form: BodyForm): Promise<void> {
    const id = response.bodyId;
    if (!id) return Promise.resolve();
    const key = `${id}:${form}`;
    const going = reading.get(key);
    if (going) return going;
    const done = readOf(response)[form];
    if (done && done.next >= Math.min(done.size, LIMIT[form])) return Promise.resolve();

    // Once the body is let go of (its entry gone), what a read finds is dropped,
    // not written back, which would bring the entry back.
    const update = (edit: (r: Read) => void) => { if (id in read) change(id, edit); };
    const work = (async () => {
        change(id, (r) => {
            r.loading = form;
            if (r.errors) delete r.errors[form];
        });
        try {
            const from = readOf(response)[form] ?? unread(response, form);
            const pieces = [from.text];
            let {next, size} = from;
            while (next < Math.min(size, LIMIT[form])) {
                const got = await BodyService.Read(id, form, next);
                pieces.push(got.text);
                size = got.size;
                // a page that reads nothing is the end, whatever the size said
                if (got.next <= next) break;
                next = got.next;
            }
            const pages = {text: pieces.join(''), next, size};
            update((r) => { r[form] = pages; });
        } catch (error) {
            const what = form === Form.FormPretty ? 'Could not indent the body.' : 'Could not read the body.';
            update((r) => {
                r.errors ??= {};
                r.errors[form] = failedWith(what, error);
            });
        } finally {
            update((r) => { r.loading = undefined; });
            reading.delete(key);
        }
    })();
    reading.set(key, work);
    return work;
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
// What was read of it goes with it, and Go releases its indented copy too.
createRoot(() => createEffect(
    () => new Set(state.open.flatMap((request) => (request.response?.bodyId ? [request.response.bodyId] : []))),
    (held, before) => {
        for (const id of before ?? []) {
            if (held.has(id)) continue;
            void BodyService.Release(id);
            setRead((all) => { delete all[id]; });
        }
    },
));
