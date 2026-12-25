// What a tab's request becomes when it is sent. Go works out what goes on the wire
// (storage.Outgoing); this gives it the request, and says for the screen what it will send.
import {FailureKind, type Failure, type Header} from "../../bindings/wayfare/internal/core/engine";
import type {SendOptions} from "../../bindings/wayfare/internal/services/requests";
import type {Request as FileRequest} from "../../bindings/wayfare/internal/store/storage";
import type {Row} from "../lib/rows";
import {BodyType, RawFormat} from "./request";
import {settings} from "../settings/settings";
import {CONTENT_TYPE} from "../lib/pretty";
import {signInToSend, toFile} from "./saved";
import {effective} from "./inherit";
import type {OpenRequest} from "./request";

const rawType: Record<RawFormat, string> = {
    [RawFormat.Text]: 'text/plain',
    [RawFormat.Xml]: 'application/xml',
    [RawFormat.Html]: 'text/html',
    [RawFormat.JavaScript]: 'application/javascript',
};

/** The Content-Type that goes with the body's type, if the type alone decides it. */
export function bodyContentType(request: OpenRequest): string | undefined {
    switch (request.bodyType) {
        case BodyType.Json: return 'application/json';
        case BodyType.Raw: return rawType[request.rawFormat];
        case BodyType.UrlEncoded: return 'application/x-www-form-urlencoded';
        case BodyType.Multipart: return 'multipart/form-data';
        default: return undefined;
    }
}

const ticked = (rows: Row[]) => rows.filter((r) => r.on && r.key);

/** Whether the body would send anything, whatever its type. */
export function holdsBody(request: OpenRequest) {
    switch (request.bodyType) {
        case BodyType.None: return false;
        case BodyType.UrlEncoded: return ticked(request.form).length > 0;
        case BodyType.Multipart: return ticked(request.multipart).length > 0;
        case BodyType.Binary: return request.file !== '';
        default: return request.body.trim() !== '';
    }
}

/** A variable with no value, or no token to be had, stops a request before it goes. */
export const stoppedBeforeSending = (failure: Failure | null | undefined) =>
    failure?.kind === FailureKind.FailureVariable || failure?.kind === FailureKind.FailureToken;

/**
 * The request Go is asked to send: as its file would hold it, but signing in
 * with what it inherits, and with a typed secret, which no file holds. It must
 * never be saved.
 */
export const toSend = (request: OpenRequest): FileRequest => ({...toFile(request), ...signInToSend(effective(request))});

/** The user's settings, as a send follows them. */
export const sendOptions = (): SendOptions => ({
    noRedirects: !settings().followRedirects,
    retries: settings().retries,
    reuse: settings().reuseConnections,
    noCookies: !settings().cookies,
    timeout: settings().timeout,
    skipVerify: !settings().verifyTls,
});

/** The headers and the text that a request sends, as written, for a run to show. */
export function asWritten(request: OpenRequest): {headers: Header[]; body: string} {
    const headers = ticked(request.headers).map((r) => ({key: r.key, value: r.value}));
    const body = request.bodyType === BodyType.Json || request.bodyType === BodyType.Raw ? request.body : '';
    const type = bodyContentType(request);
    if (body && type && !headers.some((h) => h.key.toLowerCase() === CONTENT_TYPE.toLowerCase())) {
        headers.push({key: CONTENT_TYPE, value: type});
    }
    return {headers, body};
}
