import {describe, expect, it} from 'vitest';
import {formatCss, isJsonType, prettify, previewKind} from './pretty';

describe('isJsonType', () => {
    it('is one JSON value, not one on each line', () => {
        expect(isJsonType('application/json')).toBe(true);
        expect(isJsonType('application/problem+json')).toBe(true);
        expect(isJsonType('application/x-ndjson')).toBe(false);
        expect(isJsonType('text/plain')).toBe(false);
    });
});

describe('formatCss', () => {
    it('puts one rule or declaration on a line', () => {
        expect(formatCss('a{color:red;b:c}')).toBe('a {\n  color: red;\n  b: c\n}');
    });

    it('does not end a declaration at a ; inside brackets', () => {
        expect(formatCss('a{background:url(data:x;base64,y)}')).toBe('a {\n  background: url(data:x;base64,y)\n}');
    });
});

describe('prettify', () => {
    it('indents JSON, whatever type the server called it', () => {
        expect(prettify('{"a":1}', 'text/plain')).toEqual({text: '{\n  "a": 1\n}', language: 'json'});
    });

    it('indents each line of JSON lines', () => {
        expect(prettify('{"a":1}\n{"b":2}\n', 'application/x-ndjson')).toEqual({text: '{\n  "a": 1\n}\n{\n  "b": 2\n}', language: 'json'});
    });

    it('puts each field of a form on a line, decoded', () => {
        expect(prettify('a=1&b=two%20words', 'application/x-www-form-urlencoded')).toEqual({text: 'a=1\nb=two words', language: 'text'});
    });

    it('lays out markup', () => {
        expect(prettify('<a><b/></a>', 'application/xml')).toEqual({text: '<a>\n  <b/>\n</a>', language: 'markup'});
    });

    it('gives nothing when there is no better way to show it', () => {
        expect(prettify('hello', 'text/plain')).toBeUndefined();
        expect(prettify('{"a": 1', 'application/json')).toBeUndefined();
    });
});

describe('previewKind', () => {
    it('draws pictures and PDFs, and nothing that can hold a script', () => {
        expect(previewKind('image/png')).toBe('image');
        expect(previewKind('image/jpeg')).toBe('image');
        expect(previewKind('application/pdf')).toBe('pdf');
        expect(previewKind('image/svg+xml')).toBeUndefined();
        expect(previewKind('text/html')).toBeUndefined();
        expect(previewKind('')).toBeUndefined();
    });
});
