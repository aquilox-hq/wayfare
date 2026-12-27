// Between an open tab and what is written in its file. The files use their own
// names for the choices, so that a label can change without breaking them.
import {ClientPlace, KeyPlace} from "../../bindings/wayfare/internal/core/engine";
import * as file from "../../bindings/wayfare/internal/store/storage";
import type {Method} from "../lib/method";
import {isBlank, withBlank, type Row} from "../lib/rows";
import {paramsFromUrl} from "../lib/url";
import {keptSecret} from "../lib/variables";
import {AuthType, BodyType, ClientIn, KeyIn, RawFormat} from "./request";
import type {OpenRequest, SignInValues} from "./request";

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
    [AuthType.Inherit]: file.AuthType.AuthInherit,
    [AuthType.None]: file.AuthType.AuthNone,
    [AuthType.Bearer]: file.AuthType.AuthBearer,
    [AuthType.Basic]: file.AuthType.AuthBasic,
    [AuthType.ApiKey]: file.AuthType.AuthAPIKey,
    [AuthType.OAuth2]: file.AuthType.AuthOAuth2,
};
const clientPlaces: Record<ClientIn, ClientPlace> = {
    [ClientIn.Header]: ClientPlace.ClientInHeader,
    [ClientIn.Body]: ClientPlace.ClientInBody,
};
const keyPlaces: Record<KeyIn, KeyPlace> = {
    [KeyIn.Header]: KeyPlace.InHeader,
    [KeyIn.Query]: KeyPlace.InQuery,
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

/** A sign-in in the names of the files: that of the chosen type alone, with its secret as `secret` gives it. */
function signIn(request: SignInValues, secret: (value: string) => string): file.SignIn {
    const oauth = request.auth === AuthType.OAuth2;
    const bearer = request.auth === AuthType.Bearer;
    const basic = request.auth === AuthType.Basic;
    const key = request.auth === AuthType.ApiKey;
    return {
        auth: authTypes[request.auth],
        bearer: {token: bearer ? secret(request.token) : ''},
        basic: {username: basic ? request.username : '', password: basic ? secret(request.password) : ''},
        apiKey: {
            name: key ? request.keyName : '',
            value: key ? secret(request.keyValue) : '',
            in: key ? keyPlaces[request.keyIn] : KeyPlace.$zero,
        },
        oauth2: {
            tokenUrl: oauth ? request.tokenUrl : '',
            clientId: oauth ? request.clientId : '',
            clientSecret: oauth ? secret(request.clientSecret) : '',
            scope: oauth ? request.scope : '',
            in: oauth ? clientPlaces[request.clientIn] : ClientPlace.$zero,
        },
    };
}

/** A sign-in as a file holds it, without a typed secret. */
export const toSignIn = (request: SignInValues) => signIn(request, keptSecret);

/** A sign-in with its typed secret, which Go sends, or keeps encrypted apart from the request's file. */
export const signInWithSecret = (request: SignInValues) => signIn(request, (typed) => typed);

/** The fields of a tab that are written in its file. */
export type FileFields = SignInValues & Pick<OpenRequest,
    'name' | 'method' | 'url' | 'params' | 'headers' | 'body' | 'bodyType' | 'rawFormat' | 'form' | 'multipart' | 'file' | 'pre' | 'tests'>;

/** What a request's file holds. A typed token, password or key is left out: secrets never go into these files. */
export const toFile = (request: FileFields): file.Request => ({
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
    ...toSignIn(request),
    pre: request.pre,
    tests: request.tests,
});

/** What saving a tab gives Go: what its file will hold, and a typed secret, which Go keeps apart from it. */
export const toSave = (request: FileFields): file.Request => ({...toFile(request), ...signInWithSecret(request)});

/** The sign-in of a file, as a tab or a dialog holds it. */
export const fromSignIn = (saved: file.SignIn): SignInValues => ({
    auth: shown(authTypes, saved.auth, AuthType.None),
    token: saved.bearer.token,
    username: saved.basic.username,
    password: saved.basic.password,
    keyName: saved.apiKey.name,
    keyValue: saved.apiKey.value,
    keyIn: shown(keyPlaces, saved.apiKey.in, KeyIn.Header),
    tokenUrl: saved.oauth2.tokenUrl,
    clientId: saved.oauth2.clientId,
    clientSecret: saved.oauth2.clientSecret,
    scope: saved.oauth2.scope,
    clientIn: shown(clientPlaces, saved.oauth2.in, ClientIn.Header),
});

/** A sign-in that signs in with nothing. */
export const noSignIn = (): SignInValues => ({
    auth: AuthType.None,
    token: '',
    username: '',
    password: '',
    keyName: '',
    keyValue: '',
    keyIn: KeyIn.Header,
    tokenUrl: '',
    clientId: '',
    clientSecret: '',
    scope: '',
    clientIn: ClientIn.Header,
});

/** The sign-in of a tab or a dialog alone, to copy to another. */
export const signInValues = (from: SignInValues): SignInValues => {
    const {auth, token, username, password, keyName, keyValue, keyIn, tokenUrl, clientId, clientSecret, scope, clientIn} = from;
    return {auth, token, username, password, keyName, keyValue, keyIn, tokenUrl, clientId, clientSecret, scope, clientIn};
};

/** The fields of a tab that a file fills in. */
export const fromFile = (saved: file.Request): FileFields => ({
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
    ...fromSignIn(saved),
    pre: saved.pre,
    tests: saved.tests,
});

/** Equal for two states of a tab that would save the same, its name aside. */
export const snapshot = (request: FileFields) => JSON.stringify({...toSave(request), name: ''});

/**
 * What is saved of a request, its name aside, to tell whether it has changed. Two
 * readings of a file are compared, never a tab with its file: a tab may keep
 * its rows in an order that a file does not.
 */
export const contentOf = (saved: file.Request) => snapshot(fromFile(saved));
