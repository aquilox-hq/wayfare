import {describe, expect, it} from 'vitest';
import {Method} from '../lib/method';
import {withBlank} from '../lib/rows';
import {AuthType, BodyType, ClientIn, KeyIn, RawFormat} from './request';
import {fromFile, snapshot, toFile, toSave} from './saved';
import type {OpenRequest} from './request';

const request: OpenRequest = {
    id: 1,
    name: 'Create user',
    method: Method.Post,
    url: 'https://api.test/users?page=2',
    params: withBlank([{on: true, key: 'page', value: '2'}, {on: false, key: 'debug', value: '1'}]),
    headers: withBlank([{on: true, key: 'Accept', value: 'application/json', description: 'what comes back'}]),
    body: '{"name":"Amy"}',
    bodyType: BodyType.Raw,
    rawFormat: RawFormat.Xml,
    form: withBlank([{on: false, key: 'a', value: 'b'}]),
    multipart: withBlank([{on: true, key: 'doc', value: '/tmp/a.txt', isFile: true}]),
    file: '/tmp/body.bin',
    auth: AuthType.Bearer,
    token: 'tok-secret',
    username: 'amit',
    password: 'pass-secret',
    keyName: 'X-Api-Key',
    keyValue: 'key-secret',
    keyIn: KeyIn.Query,
    tokenUrl: 'https://auth.test/token',
    clientId: 'app',
    clientSecret: 'client-secret',
    scope: 'read',
    clientIn: ClientIn.Body,
    pre: "wa.environment.set('a', 1);",
    tests: "wa.test('ok', () => {});",
    sending: false,
    note: '',
};

describe('toFile', () => {
    it('never writes a typed token, password or key', () => {
        for (const auth of Object.values(AuthType)) {
            expect(JSON.stringify(toFile({...request, auth}))).not.toContain('secret');
        }
    });

    it('keeps a secret that names variables, for the chosen type alone', () => {
        const saved = toFile({...request, auth: AuthType.Basic, password: '{{password}}', token: '{{token}}'});
        expect(saved.basic).toEqual({username: 'amit', password: '{{password}}'});
        expect(saved.bearer.token).toBe('');
    });

    it('writes a request that inherits without what its fields hold', () => {
        const saved = toFile({...request, auth: AuthType.Inherit, token: '{{token}}'});
        expect(saved.auth).toBe('inherit');
        expect(saved.bearer.token).toBe('');
    });

    it('reads back an OAuth 2.0 client', () => {
        const read = fromFile(toFile({...request, auth: AuthType.OAuth2, clientSecret: '{{secret}}'}));
        expect(read).toMatchObject({auth: AuthType.OAuth2, tokenUrl: 'https://auth.test/token', clientId: 'app', clientSecret: '{{secret}}', scope: 'read', clientIn: ClientIn.Body});
    });

    it('reads back an API key', () => {
        const read = fromFile(toFile({...request, auth: AuthType.ApiKey, keyValue: '{{key}}'}));
        expect(read).toMatchObject({auth: AuthType.ApiKey, keyName: 'X-Api-Key', keyValue: '{{key}}', keyIn: KeyIn.Query});
    });

    it('leaves out blank rows, and the params that the URL already holds', () => {
        const saved = toFile(request);
        expect(saved.headers).toHaveLength(1);
        expect(saved.params?.map((row) => row.key)).toEqual(['debug']);
    });
});

describe('fromFile', () => {
    it('reads back what toFile wrote', () => {
        const read = fromFile(toFile(request));
        expect(toFile({...request, ...read})).toEqual(toFile(request));
        expect(read.bodyType).toBe(BodyType.Raw);
        expect(read.rawFormat).toBe(RawFormat.Xml);
        expect(read.auth).toBe(AuthType.Bearer);
        expect(read.pre).toBe(request.pre);
        expect(read.tests).toBe(request.tests);
    });
});

describe('toSave', () => {
    it('holds the typed secret of the chosen type alone, for Go to keep', () => {
        const saved = toSave({...request, auth: AuthType.Bearer});
        expect(saved.bearer.token).toBe('tok-secret');
        expect(saved.basic.password).toBe('');
    });
});

describe('snapshot', () => {
    it('is the same for a new name, and differs for what is saved, a typed secret included', () => {
        expect(snapshot({...request, name: 'Other'})).toBe(snapshot(request));
        const bearer = {...request, auth: AuthType.Bearer};
        expect(snapshot({...bearer, token: 'other'})).not.toBe(snapshot(bearer));
        // of a way to sign in that is not the chosen one
        expect(snapshot({...bearer, password: 'other'})).toBe(snapshot(bearer));
        expect(snapshot({...request, body: ''})).not.toBe(snapshot(request));
        expect(snapshot({...request, tests: ''})).not.toBe(snapshot(request));
    });
});
