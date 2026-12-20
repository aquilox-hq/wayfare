// Changing what is in the active request: its fields, its key/value tables and
// its scripts. The tabs themselves are store.ts's.
import {RequestService} from "../../bindings/wayfare/internal/services/requests";
import type {Method} from "../lib/method";
import {blankRow, fileName, withBlank, type Row} from "../lib/rows";
import {paramsFromUrl, urlWithParams} from "../lib/url";
import type {AuthType, BodyType, KeyIn, OpenRequest, RawFormat} from "./request";
import {toFile} from "./saved";
import {active, edit, nameOf, update} from "./store";

/** The key/value tables of a request; each value names its field. */
export enum Table {
    Params = 'params',
    Headers = 'headers',
    /** The fields of a URL-encoded body. */
    Form = 'form',
    /** The fields of a form-data body. */
    Multipart = 'multipart',
}

export const setMethod = (method: Method) => edit((r) => { r.method = method; });
export const setBody = (body: string) => edit((r) => { r.body = body; });
export const setBodyType = (type: BodyType) => edit((r) => { r.bodyType = type; });
export const setRawFormat = (format: RawFormat) => edit((r) => { r.rawFormat = format; });
export const setFile = (path: string) => edit((r) => { r.file = path; });
export const setAuth = (auth: AuthType) => edit((r) => { r.auth = auth; });
export const setToken = (token: string) => edit((r) => { r.token = token; });
export const setUsername = (username: string) => edit((r) => { r.username = username; });
export const setPassword = (password: string) => edit((r) => { r.password = password; });
export const setKeyName = (name: string) => edit((r) => { r.keyName = name; });
export const setKeyValue = (value: string) => edit((r) => { r.keyValue = value; });
export const setKeyIn = (place: KeyIn) => edit((r) => { r.keyIn = place; });
/**
 * Take the scripts of a Postman collection, asking for the file. Returns what to
 * tell the user, or "" if no file was chosen. The scripts replace the tab's.
 */
export async function importScripts() {
    const request = active();
    const done = await RequestService.ImportScripts(nameOf(request));
    if (!done.path) return '';
    edit((r) => { r.pre = done.scripts.pre; r.tests = done.scripts.tests; });
    const notes = (done.notes ?? []).join(' ');
    return `Took the scripts of "${done.request}" from ${fileName(done.path)}. ${notes}`.trim();
}

/** Write the tab's request, scripts included, as a Postman collection. Returns what to tell the user, or "". */
export async function exportScripts() {
    const request = active();
    const done = await RequestService.ExportRequest({...toFile(request), name: nameOf(request)});
    return done.path ? `Exported to ${fileName(done.path)}. ${(done.notes ?? []).join(' ')}`.trim() : '';
}

export const setPre = (pre: string) => edit((r) => { r.pre = pre; });
export const setTests = (tests: string) => edit((r) => { r.tests = tests; });

export const setUrl = (url: string) => edit((r) => {
    r.url = url;
    r.params = withBlank(paramsFromUrl(url, r.params));
});

const syncUrl = (request: OpenRequest, table: Table) => {
    if (table === Table.Params) request.url = urlWithParams(request.url, request.params);
};

/** Writing in the blank last row ticks it and adds another. */
function grow(rows: Row[], index: number) {
    if (index !== rows.length - 1) return;
    rows[index].on = true;
    rows.push(blankRow());
}

export function setCell(table: Table, index: number, field: 'key' | 'value' | 'description', text: string) {
    edit((r) => {
        r[table][index][field] = text;
        grow(r[table], index);
        syncUrl(r, table);
    });
}

/** Turn a file field back into an empty text field. */
export function clearRowFile(index: number) {
    edit((r) => {
        r.multipart[index].isFile = false;
        r.multipart[index].value = '';
    });
}

/** Ask for a file; the answer goes to the tab that asked, whichever is active by then. */
async function chooseFile(change: (request: OpenRequest, path: string) => void) {
    const id = active().id;
    const path = await RequestService.ChooseFile();
    if (path) update(id, (r) => change(r, path));
}

export const chooseBodyFile = () => chooseFile((r, path) => { r.file = path; });

export const chooseRowFile = (index: number) => chooseFile((r, path) => {
    const row = r.multipart[index];
    if (!row) return;
    row.value = path;
    row.isFile = true;
    grow(r.multipart, index);
});

export function toggleRow(table: Table, index: number, on: boolean) {
    edit((r) => {
        r[table][index].on = on;
        syncUrl(r, table);
    });
}

export function removeRow(table: Table, index: number) {
    edit((r) => {
        r[table].splice(index, 1);
        syncUrl(r, table);
    });
}
