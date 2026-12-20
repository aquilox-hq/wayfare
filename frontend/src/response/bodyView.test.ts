import {describe, expect, it} from 'vitest';
import {Kind} from '../../bindings/wayfare/internal/core/bodytools';
import type {Response as HttpResponse} from '../../bindings/wayfare/internal/core/engine';
import {Form} from '../../bindings/wayfare/internal/services/bodies';
import {type Read, searchNote, shownBody, formOf, View, viewsOf} from './bodyView';

// Only the fields these functions read; the rest of a response is the screen's.
const response = (type: string, parts: Partial<HttpResponse> = {}) => ({
    headers: [{key: 'Content-Type', value: `${type}; charset=utf-8`}],
    body: '{"a":1}',
    shown: 7,
    size: 7,
    stopped: false,
    kind: Kind.KindText,
    bodyId: 'b1',
    url: 'https://example.com',
    ...parts,
}) as unknown as HttpResponse;

// a JSON body of 10 bytes of which the response holds the first 4
const cutJson = () => response('application/json', {body: '[1,2', shown: 4, size: 10});

describe('viewsOf', () => {
    it('offers each type the views it can be read in, the first opening', () => {
        expect(viewsOf(response('application/json'))).toEqual([View.Pretty, View.Raw]);
        expect(viewsOf(response('text/html'))).toEqual([View.Pretty, View.Raw, View.Preview]);
        expect(viewsOf(response('image/png', {kind: Kind.KindImage}))).toEqual([View.Preview, View.Hex]);
        expect(viewsOf(response('application/octet-stream', {kind: Kind.KindBinary}))).toEqual([View.Hex, View.Raw]);
    });

    it('offers no hex of a body that was not kept', () => {
        expect(viewsOf(response('image/png', {kind: Kind.KindImage, bodyId: ''}))).toEqual([View.Preview]);
        expect(viewsOf(response('application/zip', {kind: Kind.KindBinary, bodyId: ''}))).toEqual([View.Raw]);
    });
});

describe('formOf', () => {
    it('reads nothing of a body the response holds whole, except its hex', () => {
        const whole = response('application/json');
        expect(formOf(View.Pretty, whole)).toBeUndefined();
        expect(formOf(View.Raw, whole)).toBeUndefined();
        expect(formOf(View.Hex, whole)).toBe(Form.FormHex);
    });

    it('reads Go\'s indented copy for Pretty of big JSON, and the body as sent for anything else', () => {
        expect(formOf(View.Pretty, cutJson())).toBe(Form.FormPretty);
        expect(formOf(View.Raw, cutJson())).toBe(Form.FormRaw);
        const page = response('text/html', {shown: 4, size: 10});
        expect(formOf(View.Pretty, page)).toBe(Form.FormRaw);
        expect(formOf(View.Preview, page)).toBe(Form.FormRaw);
    });

    it('reads nothing for a drawing, or a body not kept', () => {
        expect(formOf(View.Preview, response('image/png', {kind: Kind.KindImage, shown: 4, size: 10}))).toBeUndefined();
        expect(formOf(View.Raw, response('application/json', {shown: 4, size: 10, bodyId: ''}))).toBeUndefined();
    });
});

describe('shownBody', () => {
    it('shows the body as sent until more is read, and says it is partial', () => {
        const shown = shownBody(View.Raw, cutJson(), {});
        expect(shown).toEqual({text: '[1,2', language: 'text', partial: true});
        const read: Read = {raw: {text: '[1,2,3,4,5]', next: 10, size: 10}};
        expect(shownBody(View.Raw, cutJson(), read)).toMatchObject({text: '[1,2,3,4,5]', partial: false});
    });

    it('shows Go\'s copy in Pretty once it is made, coloured as JSON till then', () => {
        expect(shownBody(View.Pretty, cutJson(), {})).toMatchObject({text: '[1,2', language: 'json'});
        const read: Read = {pretty: {text: '[\n  1\n]', next: 7, size: 20}};
        expect(shownBody(View.Pretty, cutJson(), read)).toEqual({text: '[\n  1\n]', language: 'json', partial: true});
    });

    it('shows text indented here', () => {
        const here = {text: '{\n  "a": 1\n}', language: 'json' as const};
        expect(shownBody(View.Pretty, response('application/json'), {}, undefined, here)).toEqual({...here, partial: false});
    });

    it('shows a filter\'s result whole, in place of any view', () => {
        expect(shownBody(View.Hex, cutJson(), {}, '[1]')).toEqual({text: '[1]', language: 'json', partial: false});
    });

    it('shows hex as it is read', () => {
        const bin = response('application/octet-stream', {kind: Kind.KindBinary, size: 32});
        expect(shownBody(View.Hex, bin, {})).toEqual({text: '', language: 'text', partial: true});
        const read: Read = {hex: {text: '00000000  00', next: 32, size: 32}};
        expect(shownBody(View.Hex, bin, read)).toEqual({text: '00000000  00', language: 'text', partial: false});
    });

    it('calls a drawn picture whole', () => {
        expect(shownBody(View.Preview, response('image/png', {kind: Kind.KindImage, shown: 4, size: 10}), {}).partial).toBe(false);
    });
});

describe('searchNote', () => {
    const note = (view: View, r: HttpResponse, read: Read) => searchNote(view, r, read, shownBody(view, r, read));

    it('says nothing when the whole body is searched', () => {
        expect(note(View.Raw, response('text/plain'), {})).toBe('');
    });

    it('says the rest is still being read', () => {
        expect(note(View.Raw, cutJson(), {loading: Form.FormRaw})).toBe('Searching what is read so far.');
    });

    it('says how much is searched of a body that is not all shown', () => {
        const read: Read = {raw: {text: '[1,2,3', next: 6, size: 10}};
        expect(note(View.Raw, cutJson(), read)).toBe('Searches the first 6 B, which is what is shown. Save the body to search the rest.');
    });

    it('says nothing of hex before any is read', () => {
        expect(note(View.Hex, response('application/zip', {kind: Kind.KindBinary}), {})).toBe('');
    });
});
