import {describe, expect, it} from 'vitest';
import {Kind} from '../../bindings/wayfare/internal/core/bodytools';
import {FailureKind, type Hop} from '../../bindings/wayfare/internal/core/engine';
import {Level} from '../../bindings/wayfare/internal/core/script';
import {appendEntry, byteLength, ConsoleFilter, bodyType, cutNote, type Entry, exchanges, isCut, isError, keeps, LEVEL_TONES, logTime, messageText, RowKind, rowsOf, Script, sentBy} from './console';

const hop: Hop = {
    method: 'POST',
    url: 'https://api.test/orders',
    sent: [{key: 'Host', value: 'api.test'}, {key: 'Authorization', value: 'Bearer abc'}],
    protocol: 'HTTP/1.1',
    status: 201,
    line: '201 Created',
    headers: [{key: 'Content-Type', value: 'application/json'}],
};

function entry(id: number, change: Partial<Entry> = {}): Entry {
    return {
        id,
        at: 0,
        agent: '',
        method: 'POST',
        url: 'https://api.test/orders',
        body: '{"a":1}',
        bodySize: 7,
        response: {
            status: 201, line: '201 Created', headers: [], cookies: [], body: '{"id":"o1"}', host: 'api.test', url: 'https://api.test/orders',
            size: 11, shown: 11, bodyId: '', stopped: false, kind: Kind.KindText, duration: 12, timing: [], reused: false, attempts: 1, hops: [hop],
        },
        pre: [],
        tests: [],
        testsError: '',
        results: [],
        ...change,
    };
}

describe('appendEntry', () => {
    it('adds at the end and lets the oldest go past the limit', () => {
        const list = [entry(1), entry(2)];
        expect(appendEntry(list, entry(3), 3).map((e) => e.id)).toEqual([1, 2, 3]);
        expect(appendEntry(list, entry(3), 2).map((e) => e.id)).toEqual([2, 3]);
        expect(list.map((e) => e.id)).toEqual([1, 2]);
    });
});

describe('rowsOf', () => {
    it('puts the Before lines first, then the request, then the Tests lines and error', () => {
        const rows = rowsOf(entry(7, {
            pre: [{level: Level.LevelLog, text: 'before'}],
            tests: [{level: Level.LevelWarn, text: 'after'}],
            testsError: 'boom',
        }));
        expect(rows.map((r) => r.kind)).toEqual([RowKind.Log, RowKind.Request, RowKind.Log, RowKind.ScriptError]);
        expect(rows[0]).toMatchObject({script: Script.Before, level: Level.LevelLog, text: 'before'});
        expect(rows[2]).toMatchObject({script: Script.Tests, level: Level.LevelWarn, text: 'after'});
        expect(new Set(rows.map((r) => r.key)).size).toBe(4);
    });

    it('takes Go’s empty lists, sent as null, as none', () => {
        expect(rowsOf(entry(1, {pre: null, tests: null})).map((r) => r.kind)).toEqual([RowKind.Request]);
    });
});

describe('keeps', () => {
    const failed = entry(2, {response: {...entry(2).response, failure: {kind: FailureKind.FailureConnect, title: 'Could not connect', message: 'refused', detail: '', attempts: 1}}});
    const rows = [
        ...rowsOf(entry(1, {tests: [{level: Level.LevelError, text: 'bad total'}, {level: Level.LevelLog, text: 'fine'}]})),
        ...rowsOf(failed),
    ];
    const kinds = (filter: ConsoleFilter, text = '') => rows.filter((r) => keeps(r, filter, text)).map((r) => (r.kind === RowKind.Request ? r.entry.id : r.text));

    it('shows rows by kind', () => {
        expect(kinds(ConsoleFilter.All)).toEqual([1, 'bad total', 'fine', 2]);
        expect(kinds(ConsoleFilter.Requests)).toEqual([1, 2]);
        expect(kinds(ConsoleFilter.Logs)).toEqual(['bad total', 'fine']);
        expect(kinds(ConsoleFilter.Errors)).toEqual(['bad total', 2]);
    });

    it('looks for the text in any case, in a request’s method, URL and status', () => {
        expect(kinds(ConsoleFilter.All, 'TOTAL')).toEqual(['bad total']);
        expect(kinds(ConsoleFilter.All, 'post https://API.test')).toEqual([1, 2]);
        expect(kinds(ConsoleFilter.All, 'could not')).toEqual([2]);
        expect(kinds(ConsoleFilter.Requests, '  created ')).toEqual([1]);
    });

    it('counts a script’s error as an error', () => {
        const [row] = rowsOf(entry(3, {testsError: 'x'})).filter((r) => r.kind === RowKind.ScriptError);
        expect(isError(row)).toBe(true);
    });
});

describe('sentBy', () => {
    it('names the agent, or only says how it was sent if it gave no name', () => {
        expect(sentBy('Some Agent')).toBe('Sent by Some Agent');
        expect(sentBy('an agent')).toBe('Sent via MCP');
        expect(sentBy('')).toBe('');
    });

    it('is found by a filter', () => {
        const [row] = rowsOf(entry(1, {agent: 'Some Agent'}));
        expect(keeps(row, ConsoleFilter.All, 'sent by some')).toBe(true);
    });
});

describe('messageText', () => {
    it('lays out a message as HTTP, the body after a blank line', () => {
        const [{request, response}] = exchanges(entry(1));
        expect(messageText(request)).toBe('POST https://api.test/orders\nHost: api.test\nAuthorization: Bearer abc\n\n{"a":1}');
        expect(messageText(response!)).toBe('HTTP/1.1 201 Created\nContent-Type: application/json\n\n{"id":"o1"}');
    });

    it('takes Go’s empty header lists, sent as null, as none', () => {
        const [{request}] = exchanges(entry(1, {body: '', response: {...entry(1).response, hops: [{...hop, sent: null}]}}));
        expect(messageText(request)).toBe('POST https://api.test/orders');
    });
});

describe('bodyType', () => {
    it('reads the Content-Type in any case, without its parameters', () => {
        const typed = (value: string, key = 'Content-Type') => bodyType({line: '', headers: [{key, value}], body: ''});
        expect(typed('application/json; charset=utf-8')).toBe('application/json');
        expect(typed('Text/HTML', 'content-type')).toBe('text/html');
        expect(bodyType({line: '', headers: [], body: ''})).toBe('');
    });
});

describe('isCut', () => {
    it('counts bytes, as Go does', () => {
        expect(isCut('é', 2)).toBe(false);
        expect(isCut('é', 3)).toBe(true);
    });
});

describe('logTime', () => {
    it('gives the local time on a 24-hour clock, to the millisecond, at a fixed length', () => {
        expect(logTime(new Date(2026, 11, 20, 14, 2, 11, 204).getTime())).toBe('14:02:11.204');
        expect(logTime(new Date(2026, 11, 20, 9, 5, 7, 4).getTime())).toBe('09:05:07.004');
    });
});

describe('exchanges', () => {
    it('puts the body under the first request and the response under the last answer', () => {
        const redirect: Hop = {...hop, status: 302, line: '302 Found', headers: [{key: 'Location', value: '/next'}]};
        const found = exchanges(entry(1, {response: {...entry(1).response, hops: [redirect, hop]}}));
        expect(found).toHaveLength(2);
        expect(found[0].request).toEqual({line: 'POST https://api.test/orders', headers: hop.sent, body: '{"a":1}'});
        expect(found[0].response).toEqual({line: 'HTTP/1.1 302 Found', headers: [{key: 'Location', value: '/next'}], body: ''});
        expect(found[1].request.body).toBe('');
        expect(found[1].response).toEqual({line: 'HTTP/1.1 201 Created', headers: hop.headers, body: '{"id":"o1"}'});
    });

    it('gives the request it would have sent for a send that never went', () => {
        expect(exchanges(entry(1, {response: {...entry(1).response, hops: null}}))).toEqual([
            {request: {line: 'POST https://api.test/orders', headers: [], body: '{"a":1}'}},
        ]);
    });

    it('gives no answer to a request that got none', () => {
        const unanswered: Hop = {...hop, protocol: '', status: 0, line: '', headers: []};
        const found = exchanges(entry(1, {response: {...entry(1).response, hops: [unanswered]}}));
        expect(found).toEqual([{request: {line: 'POST https://api.test/orders', headers: hop.sent, body: '{"a":1}'}, response: undefined}]);
    });
});

describe('byteLength and cutNote', () => {
    it('count UTF-8 bytes and say how much of a body is shown', () => {
        expect(byteLength('aé')).toBe(3);
        expect(cutNote(2048, 10240)).toBe('Only the first 2.0 KB of 10.0 KB of the body is shown.');
    });
});

describe('LEVEL_TONES', () => {
    it('colours warnings and errors only', () => {
        expect(LEVEL_TONES[Level.LevelWarn]).toBe('warning');
        expect(LEVEL_TONES[Level.LevelError]).toBe('danger');
        expect(LEVEL_TONES[Level.LevelLog]).toBeUndefined();
    });
});
