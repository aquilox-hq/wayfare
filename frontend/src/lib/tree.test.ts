import {ClientPlace, KeyPlace} from '../../bindings/wayfare/internal/core/engine';
import {describe, expect, it} from 'vitest';
import {AuthType, BodyType, RawFormat, type Library, type Saved} from '../../bindings/wayfare/internal/store/storage';
import {toTree} from './tree';

const saved = (folder: string, name: string, method: string, url: string): Saved => ({
    path: ['Shop', folder, `${name}.yaml`].filter(Boolean).join('/'),
    collection: 'Shop',
    folder,
    request: {
        name, method, url, params: null, headers: null, auth: AuthType.AuthNone, bearer: {token: ''}, basic: {username: '', password: ''}, apiKey: {name: '', value: '', in: KeyPlace.$zero}, oauth2: {tokenUrl: '', clientId: '', clientSecret: '', scope: '', in: ClientPlace.$zero}, pre: '', tests: '',
        body: {type: BodyType.BodyNone, format: RawFormat.RawText, text: '', form: null, multipart: null, file: ''},
    },
});

const list = saved('Orders', 'List orders', 'GET', '{{base}}/orders');
const create = saved('Orders', 'Create order', 'POST', '{{base}}/orders');
const login = saved('', 'Log in', 'POST', '{{base}}/login');
const other = {...saved('', 'Elsewhere', 'GET', '/x'), collection: 'Other'};
const library: Library = {
    dir: '',
    collections: [{name: 'Shop', folders: ['Orders', 'Empty']}, {name: 'Other', folders: null}],
    requests: [list, create, login, other],
    signIns: {}, problems: null,
};

describe('toTree', () => {
    it("lists a collection's folders, then the requests in none", () => {
        expect(toTree(library, 'Shop', '')).toEqual({
            folders: [
                {name: 'Orders', path: 'Shop/Orders', requests: [list, create]},
                {name: 'Empty', path: 'Shop/Empty', requests: []},
            ],
            loose: [login],
        });
    });

    it('keeps what matches a query by method, name or URL', () => {
        expect(toTree(library, 'Shop', 'post')).toEqual({
            folders: [{name: 'Orders', path: 'Shop/Orders', requests: [create]}],
            loose: [login],
        });
    });

    it('keeps what holds every word typed, in any order', () => {
        expect(toTree(library, 'Shop', 'orders get')).toEqual({
            folders: [{name: 'Orders', path: 'Shop/Orders', requests: [list]}],
            loose: [],
        });
    });

    it('keeps everything in a folder whose name matches', () => {
        expect(toTree(library, 'Shop', 'orders').folders).toEqual([{name: 'Orders', path: 'Shop/Orders', requests: [list, create]}]);
    });

    it('works with an empty library', () => {
        expect(toTree({dir: '', collections: null, requests: null, signIns: {}, problems: null}, 'Shop', '')).toEqual({folders: [], loose: []});
    });
});
