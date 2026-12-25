// What a saved request sends. The cases are shared with Go's storage.Outgoing,
// which must give the same, so a case is changed on both sides or on neither.
import {describe, expect, it, vi} from 'vitest';
import type {Request as FileRequest, SignIn} from '../../bindings/wayfare/internal/store/storage';
import {missingSecret, toSend} from './outgoing';
import type {OpenRequest} from './request';
import {fromFile} from './saved';

type Case = {
    name: string;
    path: string;
    request: Partial<FileRequest>;
    signIns?: Record<string, Partial<SignIn>>;
    sends: object;
    missing: string;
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

function sent(example: Case) {
    shown.signIns = Object.fromEntries(Object.entries(example.signIns ?? {}).map(([dir, signIn]) => [dir, filled(noSignIn, signIn)]));
    const file = filled(empty, example.request) as unknown as FileRequest;
    const request: OpenRequest = {...fromFile(file), id: 1, path: example.path, sending: false, note: ''};
    // the rest are the user's settings, not the request's
    const {method, url, headers, encoding, body, fields, file: upload, token, basic, apiKey, oauth2} = toSend(request);
    return {sends: {method, url, headers, encoding, body, fields, file: upload, token, basic, apiKey, oauth2}, missing: missingSecret(request) ?? ''};
}

describe('what a saved request sends', () => {
    it.each(cases)('$name', (example) => {
        expect(sent(example)).toEqual({sends: example.sends, missing: example.missing});
    });
});
