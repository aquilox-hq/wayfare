import {describe, expect, it} from 'vitest';
import {search, searchGroups, wordsOf} from './search';

const named = (...labels: string[]) => labels.map((label) => ({label}));
const labels = (found: {label: string}[]) => found.map((f) => f.label);

describe('wordsOf', () => {
    it('gives the words in lower case, without the spaces round them', () => {
        expect(wordsOf('  Get   Users ')).toEqual(['get', 'users']);
        expect(wordsOf('   ')).toEqual([]);
    });
});

describe('search', () => {
    it('keeps everything, in its order, when nothing is typed', () => {
        expect(labels(search(named('b', 'a'), ''))).toEqual(['b', 'a']);
    });

    it('keeps those holding every word, in any order and case', () => {
        expect(labels(search(named('List users', 'Get user', 'List orders'), 'USER list'))).toEqual(['List users']);
    });

    it('puts the closest first: the start of the name, of a word, inside a word, then the other words', () => {
        const items = [{label: 'Preferences', also: 'set'}, {label: 'Reset'}, {label: 'Change settings'}, {label: 'Settings'}];
        expect(labels(search(items, 'set'))).toEqual(['Settings', 'Change settings', 'Reset', 'Preferences']);
    });

    it('takes a name apart at anything that is not a letter or a digit', () => {
        expect(labels(search(named('reuser', 'get-user', 'Über_user'), 'user'))).toEqual(['get-user', 'Über_user', 'reuser']);
    });

    it('keeps the order of those equally close', () => {
        expect(labels(search(named('Use b', 'Use a'), 'use'))).toEqual(['Use b', 'Use a']);
    });

    it('takes what is typed as text, not as a pattern', () => {
        expect(labels(search(named('a.b', 'axb'), 'a.b'))).toEqual(['a.b']);
    });
});

describe('searchGroups', () => {
    it('puts the group with the closest match first', () => {
        const groups = searchGroups([named('Update settings'), named('New tab'), named('Settings')], 'settings');
        expect(groups.map(labels)).toEqual([['Settings'], ['Update settings']]);
    });

    it('keeps the order of groups whose best matches are equally close', () => {
        const groups = searchGroups([named('Timeout one'), named('Timeout two')], 'timeout');
        expect(groups.map(labels)).toEqual([['Timeout one'], ['Timeout two']]);
    });
});
