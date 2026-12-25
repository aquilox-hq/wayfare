// What a request sends. The cases are shared with Go's storage.Outgoing, which
// works out what goes on the wire: here, that Go is given the right request, and
// that the screen says the same as Go sends.
import {describe, expect, it, vi} from 'vitest';
import type {APIKey, BasicAuth, Header, OAuth2} from '../../bindings/wayfare/internal/core/engine';
import type {Request as FileRequest, SignIn} from '../../bindings/wayfare/internal/store/storage';
import {asWritten, toSend} from './outgoing';
import type {OpenRequest} from './request';
import {fromFile, toFile} from './saved';

type Case = {
    name: string;
    path: string;
    request: Partial<FileRequest>;
    signIns?: Record<string, Partial<SignIn>>;
    /** The parts of what Go gives its engine that are compared here. */
    sends: {headers: Header[]; body: string; token: string; basic: BasicAuth | null; apiKey: APIKey | null; oauth2: OAuth2 | null};
};

const [text] = Object.values(import.meta.glob<string>('../../../internal/store/storage/testdata/outgoing.json', {query: '?raw', import: 'default', eager: true}));
const cases = JSON.parse(text) as Case[];

// the listing that a request inherits from
const shown = vi.hoisted(() => ({signIns: {} as object}));
vi.mock('../collections/collections', () => ({library: () => shown, currentCollection: () => 'Shop'}));
vi.mock('../settings/settings', () => ({settings: () => ({})}));

// what Go gives for a part that a file does not have
const noSignIn = {
    auth: '',
    bearer: {token: ''},
    basic: {username: '', password: ''},
    apiKey: {name: '', value: '', in: ''},
    oauth2: {tokenUrl: '', clientId: '', clientSecret: '', scope: '', in: ''},
};
const empty = {name: '', method: '', url: '', params: null, headers: null, body: {type: '', format: '', text: '', form: null, multipart: null, file: ''}, ...noSignIn, pre: '', tests: ''};

type Parts = Record<string, unknown>;
/** Fill in what a case leaves out, a level into each part. */
const filled = (blank: Parts, given: Parts): Parts => Object.fromEntries(Object.entries(blank).map(([name, value]) => [
    name,
    value !== null && typeof value === 'object' ? {...value, ...(given[name] as Parts)} : given[name] ?? value,
]));

function tabOf(example: Case): OpenRequest {
    shown.signIns = Object.fromEntries(Object.entries(example.signIns ?? {}).map(([dir, signIn]) => [dir, filled(noSignIn, signIn)]));
    const file = filled(empty, example.request) as unknown as FileRequest;
    return {...fromFile(file), id: 1, path: example.path, sending: false, note: ''};
}

describe.each(cases)('$name', (example) => {
    const {sends} = example;

    it('gives Go the sign-in it is sent with', () => {
        const {auth, bearer, basic, apiKey, oauth2} = toSend(tabOf(example));
        expect({
            token: bearer.token,
            basic: auth === 'basic' ? basic : null,
            apiKey: auth === 'apikey' ? apiKey : null,
            oauth2: auth === 'oauth2' ? oauth2 : null,
        }).toEqual({token: sends.token, basic: sends.basic, apiKey: sends.apiKey, oauth2: sends.oauth2});
    });

    it('gives Go the rest as its file would hold it', () => {
        const tab = tabOf(example);
        const blank = {auth: '', bearer: null, basic: null, apiKey: null, oauth2: null};
        expect({...toSend(tab), ...blank}).toEqual({...toFile(tab), ...blank});
    });

    it('shows the headers and the text that Go sends', () => {
        expect(asWritten(tabOf(example))).toEqual({headers: sends.headers, body: sends.body});
    });
});
