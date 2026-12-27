import {describe, expect, it} from "vitest";
import {fromJson, SECRET_MARK, toJson} from "./envJson";

const before = [
    {key: 'baseUrl', value: 'https://a.test', off: false, secret: false},
    {key: 'token', value: 'abc', off: false, secret: true},
    {key: 'debug', value: '1', off: true, secret: false},
    {key: '', value: 'stray', off: false, secret: false},
];

describe('environment as JSON', () => {
    it('hides Secret values and leaves out rows without a name', () => {
        expect(JSON.parse(toJson(before))).toEqual({baseUrl: 'https://a.test', token: SECRET_MARK, debug: '1'});
    });

    it('keeps what JSON cannot say: off, Secret, and a Secret value left alone', () => {
        const edited = fromJson(toJson(before).replace('https://a.test', 'https://b.test'), before);
        expect(edited).toEqual({variables: [
            {key: 'baseUrl', value: 'https://b.test', off: false, secret: false},
            {key: 'token', value: 'abc', off: false, secret: true},
            {key: 'debug', value: '1', off: true, secret: false},
        ]});
    });

    it('keeps a Secret value that could not be decrypted, until a new one is given', () => {
        const locked = [{key: 'token', value: '', off: false, secret: true, locked: 'QUJD'}];
        expect(fromJson(toJson(locked), locked)).toEqual({variables: locked});
        expect(fromJson('{"token": "new"}', locked)).toEqual({variables: [{key: 'token', value: 'new', off: false, secret: true}]});
    });

    it('adds, removes and changes, taking numbers as text', () => {
        expect(fromJson('{"token": "new", "port": 8080}', before)).toEqual({variables: [
            {key: 'token', value: 'new', off: false, secret: true},
            {key: 'port', value: '8080', off: false, secret: false},
        ]});
    });

    it('says what is wrong', () => {
        expect(fromJson('{"a": ', [])).toHaveProperty('error', expect.stringContaining('not valid JSON'));
        expect(fromJson('["a"]', [])).toHaveProperty('error', expect.stringContaining('one object'));
        expect(fromJson('{"a": {"b": 1}}', [])).toHaveProperty('error', 'The value of “a” is not text: write it in quotes.');
        expect(fromJson('{" ": "x"}', [])).toHaveProperty('error', 'Every variable needs a name.');
    });
});
