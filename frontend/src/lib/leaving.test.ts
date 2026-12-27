import {describe, expect, it} from 'vitest';
import {closingLoses, leavingLoses} from './leaving';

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

describe('closingLoses', () => {
    const changed = {unsaved: true, secret: false};
    const typed = {unsaved: false, secret: true};

    it('says what a tab would lose', () => {
        expect(closingLoses('Login', [changed])).toBe('“Login” has unsaved changes. Closing it loses them.');
        expect(closingLoses('Login', [typed])).toBe('“Login” has a typed token, password or key, which is never saved. Closing the tab loses it.');
        expect(closingLoses('Login', [{unsaved: true, secret: true}])).toBe('“Login” has unsaved changes, and a typed token, password or key, which is never saved. Closing the tab loses them.');
    });

    it('counts several tabs, and names only what they hold', () => {
        expect(closingLoses('Login', [changed, changed])).toBe('2 tabs have unsaved changes. Closing them loses these.');
        expect(closingLoses('Login', [changed, typed])).toBe('2 tabs have unsaved changes or typed tokens, passwords or keys, which are never saved. Closing them loses these.');
    });
});
