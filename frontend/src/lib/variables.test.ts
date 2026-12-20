import {describe, expect, it} from 'vitest';
import {completion, ghostText, matchingNames, variableParts, typedName, keptSecret} from "./variables";

const complete = (text: string, caret: number, name: string) => {
    const {from, to, insert} = completion(text, caret, name);
    return text.slice(0, from) + insert + text.slice(to);
};

describe('typedName', () => {
    it('is what follows the braces, up to the caret', () => {
        expect(typedName('{{b', 3)).toBe('b');
        expect(typedName('https://{{', 10)).toBe('');
        expect(typedName('{{ base', 7)).toBe('base');
        expect(typedName('{{base}}', 4)).toBe('ba');
    });

    it('is nothing outside an open variable', () => {
        expect(typedName('{b', 2)).toBeUndefined();
        expect(typedName('{{base}}', 8)).toBeUndefined();
        expect(typedName('{{base}}/users', 14)).toBeUndefined();
    });
});

describe('matchingNames', () => {
    const names = ['baseUrl', 'token', 'Bearer', 'build', 'branch'];

    it('offers at most three that start the same, whatever the case', () => {
        expect(matchingNames(names, 'b')).toEqual(['baseUrl', 'Bearer', 'build']);
        expect(matchingNames(names, 'BASE')).toEqual(['baseUrl']);
        expect(matchingNames(names, '')).toEqual(['baseUrl', 'token', 'Bearer']);
        expect(matchingNames(names, 'url')).toEqual([]);
    });
});

describe('completion', () => {
    it('writes the name and closes it', () => {
        expect(complete('{{b', 3, 'baseUrl')).toBe('{{baseUrl}}');
        expect(complete('{{BA/users', 4, 'baseUrl')).toBe('{{baseUrl}}/users');
    });

    it('replaces a name that is already closed', () => {
        expect(complete('{{ba}}/users', 4, 'baseUrl')).toBe('{{baseUrl}}/users');
        expect(complete('{{basePath}}', 6, 'baseUrl')).toBe('{{baseUrl}}');
    });

    it('leaves the next variable alone', () => {
        expect(complete('{{b/{{id}}', 3, 'baseUrl')).toBe('{{baseUrl}}/{{id}}');
    });

});

describe('ghostText', () => {
    it('is the rest of the name, at the end of the text or before more of it', () => {
        expect(ghostText('{{b', 3, 'baseUrl')).toBe('aseUrl}}');
        expect(ghostText('{{b/posts', 3, 'baseUrl')).toBe('aseUrl}}');
    });

    it('does not repeat braces that are already there', () => {
        expect(ghostText('{{ba}}/posts', 4, 'baseUrl')).toBe('seUrl');
    });

    it('is nothing inside a longer name', () => {
        expect(ghostText('{{basePath}}', 4, 'baseUrl')).toBe('');
    });
});

describe('variableParts', () => {
    it('marks each {{name}}, and nothing else', () => {
        expect(variableParts('Bearer {{token}}?a=1')).toEqual([
            {text: 'Bearer ', kind: 'plain'},
            {text: '{{token}}', kind: 'variable'},
            {text: '?a=1', kind: 'plain'},
        ]);
        expect(variableParts('{{b')).toEqual([{text: '{{b', kind: 'plain'}]);
    });
});

describe('keptSecret', () => {
    it('keeps only what names variables', () => {
        expect(keptSecret('{{token}}')).toBe('{{token}}');
        expect(keptSecret('Bearer {{a}} {{b}}')).toBe('Bearer {{a}} {{b}}');
        expect(keptSecret('abc{{token}}')).toBe('');
        expect(keptSecret('s3cret')).toBe('');
    });
});
