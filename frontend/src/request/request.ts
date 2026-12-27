// An open request, and the choices it is made of, as they are named on screen.
import type {Failure, Response as HttpResponse} from "../../bindings/wayfare/internal/core/engine";
import type {Result as TestResult} from "../../bindings/wayfare/internal/core/script";
import type {Method} from "../lib/method";
import type {Row} from "../lib/rows";

export enum AuthType {
    None = 'No auth',
    Inherit = 'Inherit from parent',
    Bearer = 'Bearer token',
    Basic = 'Basic auth',
    ApiKey = 'API key',
    OAuth2 = 'OAuth 2.0',
}

/** Where an API key is sent. */
export enum KeyIn {
    Header = 'Header',
    Query = 'Query parameter',
}

export enum BodyType {
    None = 'None',
    Json = 'JSON',
    Raw = 'Raw',
    UrlEncoded = 'URL encoded',
    Multipart = 'Form-data',
    Binary = 'Binary',
}

export enum RawFormat {
    Text = 'Text',
    Xml = 'XML',
    Html = 'HTML',
    JavaScript = 'JavaScript',
}

/** Where an OAuth 2.0 client's ID and secret are sent. */
export enum ClientIn {
    Header = 'Basic auth header',
    Body = 'Request body',
}

/** How to sign in: the type picked, and what each type sends. */
export type SignInValues = {
    auth: AuthType;
    token: string;
    /** What Basic auth sends. */
    username: string;
    password: string;
    /** What an API key sends, and where. */
    keyName: string;
    keyValue: string;
    keyIn: KeyIn;
    /** What gets an OAuth 2.0 token, with the client credentials grant. */
    tokenUrl: string;
    clientId: string;
    clientSecret: string;
    scope: string;
    clientIn: ClientIn;
};

export type OpenRequest = SignInValues & {
    id: number;
    name: string;
    /** Where it is saved; none until it first is. */
    path?: string;
    /** Until then, where it was started from: collection or collection/folder. */
    place?: string;
    /** What the file or history entry holds, to tell whether the tab has changed since. */
    snapshot?: string;
    saveError?: string;
    /** What its file held when the tab last took it or wrote it; see contentOf. */
    onDisk?: string;
    /** The file holds something else now, which the tab has not taken; see follow.ts. */
    fileChanged?: boolean;
    /** A secret was saved for it, but cannot be decrypted on this computer. */
    secretLocked?: boolean;
    method: Method;
    url: string;
    params: Row[];
    headers: Row[];
    body: string;
    bodyType: BodyType;
    rawFormat: RawFormat;
    form: Row[];
    multipart: Row[];
    /** The path of a binary body, or empty. */
    file: string;
    /** The scripts, before the request is sent and on its response; see internal/script. */
    pre: string;
    tests: string;
    sending: boolean;
    response?: HttpResponse;
    /** What each script found on the last send; none if it was not run. */
    preResult?: TestResult;
    testResult?: TestResult;
    /** Why the last send brought no response. */
    failure?: Failure;
    /** Shown while there is no response and no failure. */
    note: string;
    /** The history entry it was opened from; see entryKey. */
    entry?: string;
};
