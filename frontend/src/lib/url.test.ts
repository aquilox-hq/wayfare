import {describe, expect, it} from 'vitest';
import {hasQuery, paramsFromUrl, urlName, splitParts, urlParts, urlPath, urlWithParams} from './url';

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
    it('marks the variables, and the names and values of the query', () => {
        expect(urlParts('{{base}}/a?q=1&r={{r}}&s=2')).toEqual([
            {text: '{{base}}', kind: 'variable'},
            {text: '/a', kind: 'plain'},
            {text: '?q=', kind: 'name'},
            {text: '1', kind: 'value'},
            {text: '&r=', kind: 'name'},
            {text: '{{r}}', kind: 'variable'},
            {text: '&s=', kind: 'name'},
            {text: '2', kind: 'value'},
        ]);
    });

    it('keeps a value whole that holds signs of its own', () => {
        expect(urlParts('/a?next=/b?c=d')).toEqual([
            {text: '/a', kind: 'plain'},
            {text: '?next=', kind: 'name'},
            {text: '/b?c=d', kind: 'value'},
        ]);
    });

    it('has no query without a question mark', () => {
        expect(urlParts('https://x.io/a=1')).toEqual([{text: 'https://x.io/a=1', kind: 'plain'}]);
        expect(urlParts('')).toEqual([]);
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
