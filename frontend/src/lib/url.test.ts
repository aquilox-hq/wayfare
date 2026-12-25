import {describe, expect, it} from 'vitest';
import {hasQuery, paramsFromUrl, serverOf, urlName, splitParts, urlParts, urlPath, urlWithParams} from './url';

describe('paramsFromUrl', () => {
    it('reads each pair of the query, a key with no value too', () => {
        expect(paramsFromUrl('https://x.io/a?b=1&c&d=x=y', [])).toEqual([
            {on: true, key: 'b', value: '1'},
            {on: true, key: 'c', value: ''},
            {on: true, key: 'd', value: 'x=y'},
        ]);
    });

    it('keeps the rows switched off, and the descriptions of those still there', () => {
        const previous = [
            {on: true, key: 'b', value: '0', description: 'the page'},
            {on: false, key: 'e', value: '5'},
        ];
        expect(paramsFromUrl('https://x.io/a?b=2', previous)).toEqual([
            {on: true, key: 'b', value: '2', description: 'the page'},
            {on: false, key: 'e', value: '5'},
        ]);
    });

    it('never percent-encodes a variable', () => {
        expect(paramsFromUrl('{{base}}/a?id={{id}}', [])).toEqual([{on: true, key: 'id', value: '{{id}}'}]);
    });
});

describe('urlWithParams', () => {
    it('replaces the query with the rows that are on', () => {
        const rows = [
            {on: true, key: 'b', value: '1'},
            {on: false, key: 'c', value: '2'},
            {on: true, key: 'flag', value: ''},
        ];
        expect(urlWithParams('https://x.io/a?old=1', rows)).toBe('https://x.io/a?b=1&flag');
    });

    it('drops the "?" when no row is on', () => {
        expect(urlWithParams('https://x.io/a?old=1', [])).toBe('https://x.io/a');
    });
});

describe('urlParts', () => {
    it('marks the variables and the query values', () => {
        expect(urlParts('{{base}}/a?q=1')).toEqual([
            {text: '{{base}}', kind: 'variable'},
            {text: '/a?q', kind: 'plain'},
            {text: '=', kind: 'plain'},
            {text: '1', kind: 'value'},
        ]);
    });
});

describe('urlName', () => {
    it('names a request by its path, without filler, with ids as {id}', () => {
        expect(urlName('https://api.x.io/api/v1/users/42/posts?page=2')).toBe('users/{id}/posts');
        expect(urlName('{{base}}/orders/3f2b8c1e-5d4a-4b6f-9a7e-1c2d3e4f5a6b')).toBe('orders/{id}');
    });

    it('keeps the filler when there is nothing else', () => {
        expect(urlName('https://x.io/api/v2')).toBe('api/v2');
    });

    it('names at most three parts', () => {
        expect(urlName('https://x.io/a/b/c/d')).toBe('a/b/c');
    });

    it('is empty for an address with no path', () => {
        expect(urlName('https://x.io')).toBe('');
    });
});

describe('hasQuery', () => {
    it('needs something after the "?", before any fragment', () => {
        expect(hasQuery('https://x.io/a?b')).toBe(true);
        expect(hasQuery('https://x.io/a?')).toBe(false);
        expect(hasQuery('https://x.io/a?#top')).toBe(false);
    });
});

describe('urlPath', () => {
    it('leaves out the scheme and the host', () => {
        expect(urlPath('https://x.io/a/b?c=1')).toBe('/a/b?c=1');
    });

    it('shows an address with no path whole', () => {
        expect(urlPath('https://x.io')).toBe('x.io');
        expect(urlPath('https://x.io/')).toBe('x.io/');
    });
});

describe('splitParts', () => {
    it('splits between parts and within one, keeping their colours', () => {
        expect(splitParts(urlParts('{{b/posts'), 3)).toEqual([
            [{text: '{{b', kind: 'plain'}],
            [{text: '/posts', kind: 'plain'}],
        ]);
        const [before, after] = splitParts(urlParts('{{a}}/{{ba}}'), 10);
        expect(before).toEqual([{text: '{{a}}', kind: 'variable'}, {text: '/', kind: 'plain'}, {text: '{{ba', kind: 'plain'}]);
        expect(after).toEqual([{text: '}}', kind: 'plain'}]);
    });
});

describe('serverOf', () => {
    it('is the scheme and the server, without the path or the query', () => {
        expect(serverOf(' https://api.test:8080/users?page=2')).toBe('https://api.test:8080');
        expect(serverOf('api.test?page=2')).toBe('api.test');
        expect(serverOf('{{baseUrl}}/users')).toBe('{{baseUrl}}');
        expect(serverOf('')).toBe('');
    });

    it('tells apart addresses that only look the same', () => {
        expect(serverOf('http://api.test/a')).not.toBe(serverOf('https://api.test/a'));
        expect(serverOf('https://api.test@other.test/a')).not.toBe(serverOf('https://api.test/a'));
        expect(serverOf('{{baseUrl}}.other.test/a')).not.toBe(serverOf('{{baseUrl}}/a'));
    });
});
