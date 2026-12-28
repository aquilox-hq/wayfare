import {describe, expect, it} from 'vitest';
import {closingLoses, leavingLoses} from './leaving';

const nothing = {unsaved: 0, running: false, agents: '', tabs: false};

describe('leavingLoses', () => {
    it('is empty when nothing would be lost', () => {
        expect(leavingLoses(nothing, 'Quitting')).toBe('');
    });

    it('names each thing that would be', () => {
        expect(leavingLoses({...nothing, unsaved: 2, running: true}, 'Restarting')).toBe('2 tabs have unsaved changes. Restarting discards them. A test run is in progress. Restarting stops it.');
        expect(leavingLoses({...nothing, agents: 'Some Agent is running Shop.'}, 'Quitting')).toBe('Some Agent is running Shop. Quitting stops that.');
        expect(leavingLoses({...nothing, tabs: true}, 'Quitting')).toBe('The list of open tabs could not be saved, so they may not open again.');
    });
});

describe('closingLoses', () => {
    it('names one tab, and counts several', () => {
        expect(closingLoses('Login', 1)).toBe('“Login” has unsaved changes. Closing it loses them.');
        expect(closingLoses('Login', 2)).toBe('2 tabs have unsaved changes. Closing them loses these.');
    });
});
