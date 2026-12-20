// What a tab's request becomes when it is sent: the ticked rows, the body of its type, and the token.
import {Encoding, FailureKind, type Failure, type Request as HttpRequest} from "../../bindings/wayfare/internal/core/engine";
import type {Row} from "../lib/rows";
import {AuthType, BodyType, RawFormat} from "./request";
import {settings} from "../settings/settings";
import {CONTENT_TYPE} from "../lib/pretty";
import {clientPlaces, keyPlaces} from "./saved";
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

function bodyToSend(request: OpenRequest): Pick<HttpRequest, 'encoding' | 'body' | 'fields' | 'file'> {
    const none = {encoding: Encoding.EncodingRaw, body: '', fields: [], file: ''};
    const fields = (rows: Row[]) => ticked(rows).map((r) => ({key: r.key, value: r.value, isFile: r.isFile ?? false}));
    switch (request.bodyType) {
        case BodyType.None: return none;
        case BodyType.UrlEncoded: return {...none, encoding: Encoding.EncodingURL, fields: fields(request.form)};
        case BodyType.Multipart: return {...none, encoding: Encoding.EncodingMultipart, fields: fields(request.multipart)};
        case BodyType.Binary: return {...none, encoding: Encoding.EncodingFile, file: request.file};
        default: return {...none, body: request.body};
    }
}

/** The token a request sends: the one typed in its tab, if its auth uses one. */
export const tokenOf = (request: OpenRequest) => (request.auth === AuthType.Bearer ? request.token : '');

/**
 * What a request is missing to sign in, if anything, and what to do about it, as
 * after it is reopened: a typed secret is not saved.
 */
export function missingSecret(request: OpenRequest): string | undefined {
    const signed = effective(request);
    const missing =
        signed.auth === AuthType.Bearer && !signed.token.trim() ? 'sends a bearer token, and has none'
        : signed.auth === AuthType.Basic && !signed.password ? 'signs in with Basic auth, and has no password'
        : signed.auth === AuthType.ApiKey && !signed.keyValue ? 'sends an API key, and it has no value'
        : signed.auth === AuthType.OAuth2 && !signed.clientSecret ? 'signs in with OAuth 2.0, and has no client secret'
        : undefined;
    if (!missing) return undefined;
    const fix = request.auth === AuthType.Inherit ? 'set a {{variable}} on its folder or collection' : 'open it and enter one';
    return `${missing}: a typed secret is not saved, so ${fix}`;
}

/** A variable with no value, or no token to be had, stops a request before it goes. */
export const stoppedBeforeSending = (failure: Failure | null | undefined) =>
    failure?.kind === FailureKind.FailureVariable || failure?.kind === FailureKind.FailureToken;

/**
 * What the engine is asked to send: the ticked headers, the body of the chosen
 * type, and what it signs in with. A text body with no Content-Type is given
 * one here; the engine does it for forms and files.
 */
export function toSend(request: OpenRequest): HttpRequest {
    const signed = effective(request);
    const headers = ticked(request.headers).map((r) => ({key: r.key, value: r.value}));
    const body = bodyToSend(request);
    const type = bodyContentType(request);
    if (body.body && type && !headers.some((h) => h.key.toLowerCase() === CONTENT_TYPE.toLowerCase())) {
        headers.push({key: CONTENT_TYPE, value: type});
    }
    return {
        method: request.method,
        url: request.url,
        headers,
        ...body,
        token: tokenOf(signed),
        basic: signed.auth === AuthType.Basic ? {username: signed.username, password: signed.password} : null,
        apiKey: signed.auth === AuthType.ApiKey ? {name: signed.keyName, value: signed.keyValue, in: keyPlaces[signed.keyIn]} : null,
        oauth2: signed.auth === AuthType.OAuth2
            ? {tokenUrl: signed.tokenUrl, clientId: signed.clientId, clientSecret: signed.clientSecret, scope: signed.scope, in: clientPlaces[signed.clientIn]}
            : null,
        noRedirects: !settings().followRedirects,
        retries: settings().retries,
        reuse: settings().reuseConnections,
        noCookies: !settings().cookies,
        timeout: settings().timeout,
        skipVerify: !settings().verifyTls,
    };
}
