import {describe, expect, it} from 'vitest';
import {errorSentence, errorText, failedWith} from './errors';

describe('errorText', () => {
    it('gives an Error its message alone, without "Error:"', () => {
        expect(errorText(new Error('the file is larger than 50 MB'))).toBe('the file is larger than 50 MB');
    });

    it('shows anything else as it is', () => {
        expect(errorText('the environment is gone')).toBe('the environment is gone');
        expect(errorText(42)).toBe('42');
        expect(errorText(undefined)).toBe('undefined');
    });
});

describe('errorSentence', () => {
    it("raises the first letter of Go's error and ends it with a full stop", () => {
        expect(errorSentence(new Error('the file is larger than 50 MB'))).toBe('The file is larger than 50 MB.');
    });

    it('keeps a mark that already ends the sentence', () => {
        expect(errorSentence(new Error('no such file. Pick another one.'))).toBe('No such file. Pick another one.');
        expect(errorSentence('is the server up?')).toBe('Is the server up?');
    });

    it('gives nothing for an empty error', () => {
        expect(errorSentence(new Error(''))).toBe('');
        expect(errorSentence('  ')).toBe('');
    });
});

describe('failedWith', () => {
    it('puts what could not be done before why', () => {
        expect(failedWith('Could not save.', new Error('permission denied'))).toBe('Could not save. Permission denied.');
    });

    it('says only what could not be done when there is no why', () => {
        expect(failedWith('Could not save.', new Error(''))).toBe('Could not save.');
    });
});
