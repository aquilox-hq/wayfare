// Between an open tab and what is written in its file. The files use their own
// names for the choices, so that a label can change without breaking them.
import * as file from "../../bindings/wayfare/internal/store/storage";
import type {Method} from "../design-system/method";
import {isBlank, withBlank, type Row} from "../lib/rows";
import {paramsFromUrl} from "../lib/url";
import {AuthType, BodyType, RawFormat} from "./request";
import type {OpenRequest} from "./request";

const bodyTypes: Record<BodyType, file.BodyType> = {
    [BodyType.None]: file.BodyType.BodyNone,
    [BodyType.Json]: file.BodyType.BodyJSON,
    [BodyType.Raw]: file.BodyType.BodyRaw,
    [BodyType.UrlEncoded]: file.BodyType.BodyURLEncoded,
    [BodyType.Multipart]: file.BodyType.BodyMultipart,
    [BodyType.Binary]: file.BodyType.BodyBinary,
};
const rawFormats: Record<RawFormat, file.RawFormat> = {
    [RawFormat.Text]: file.RawFormat.RawText,
    [RawFormat.Xml]: file.RawFormat.RawXML,
    [RawFormat.Html]: file.RawFormat.RawHTML,
    [RawFormat.JavaScript]: file.RawFormat.RawJavaScript,
};
const authTypes: Record<AuthType, file.AuthType> = {
    [AuthType.None]: file.AuthType.AuthNone,
    [AuthType.Bearer]: file.AuthType.AuthBearer,
};

/** The screen's name for a value in a file, or the fallback for one it does not know. */
const shown = <T extends string>(names: Record<T, string>, value: string, fallback: T): T =>
    (Object.keys(names) as T[]).find((name) => names[name] === value) ?? fallback;

const toRows = (rows: Row[]): file.Row[] => rows.filter((r) => !isBlank(r)).map((r) => ({
    key: r.key,
    value: r.value,
    description: r.description ?? '',
    off: !r.on,
    file: r.isFile ?? false,
}));

const fromRows = (rows: file.Row[] | null): Row[] => (rows ?? []).map((r) => ({
    on: !r.off,
    key: r.key,
    value: r.value,
    description: r.description || undefined,
    isFile: r.file || undefined,
}));

/** What saving a tab writes. The token is left out: secrets never go into files. */
export const toFile = (request: OpenRequest): file.Request => ({
    name: request.name,
    method: request.method,
    url: request.url,
    // the URL already holds the rest
    params: toRows(request.params.filter((r) => !r.on || r.description)),
    headers: toRows(request.headers),
    body: {
        type: bodyTypes[request.bodyType],
        format: rawFormats[request.rawFormat],
        text: request.body,
        form: toRows(request.form),
        multipart: toRows(request.multipart),
        file: request.file,
    },
    auth: authTypes[request.auth],
    pre: request.pre,
    tests: request.tests,
});

/** The fields of a tab that a file fills in. */
export const fromFile = (saved: file.Request) => ({
    name: saved.name,
    method: saved.method as Method,
    url: saved.url,
    params: withBlank(paramsFromUrl(saved.url, fromRows(saved.params))),
    headers: withBlank(fromRows(saved.headers)),
    body: saved.body.text,
    bodyType: shown(bodyTypes, saved.body.type, BodyType.Json),
    rawFormat: shown(rawFormats, saved.body.format, RawFormat.Text),
    form: withBlank(fromRows(saved.body.form)),
    multipart: withBlank(fromRows(saved.body.multipart)),
    file: saved.body.file,
    auth: shown(authTypes, saved.auth, AuthType.None),
    pre: saved.pre,
    tests: saved.tests,
});

/** Equal for two states of a tab that would write the same file, its name aside. */
export const snapshot = (request: OpenRequest) => JSON.stringify({...toFile(request), name: ''});
