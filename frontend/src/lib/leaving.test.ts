import {describe, expect, it} from 'vitest';
import {leavingLoses} from './leaving';

const nothing = {unsaved: 0, secrets: 0, running: false, tabs: false};

describe('leavingLoses', () => {
    it('is empty when nothing would be lost', () => {
        expect(leavingLoses(nothing, 'Quitting')).toBe('');
    });

    it('names each thing that would be', () => {
        expect(leavingLoses({...nothing, secrets: 1}, 'Quitting')).toBe('1 tab has a typed token, password or key, which is never kept. Quitting discards it.');
        expect(leavingLoses({...nothing, unsaved: 2, running: true}, 'Restarting')).toBe('2 tabs have unsaved changes. Restarting discards them. A test run is in progress. Restarting stops it.');
        expect(leavingLoses({...nothing, tabs: true}, 'Quitting')).toBe('The list of open tabs could not be saved, so they may not open again.');
    });
});
