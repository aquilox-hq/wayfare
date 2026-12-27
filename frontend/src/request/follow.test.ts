import {describe, expect, it} from 'vitest';
import {Method} from '../lib/method';
import {withBlank} from '../lib/rows';
import {follow, Follow} from './follow';
import {AuthType, BodyType, RawFormat, type OpenRequest} from './request';
import {contentOf, noSignIn, snapshot, toSave, type FileFields} from './saved';

const fields: FileFields = {
    name: 'List users',
    method: Method.Get,
    url: 'https://api.test/users',
    params: withBlank([]),
    headers: withBlank([]),
    body: '',
    bodyType: BodyType.None,
    rawFormat: RawFormat.Text,
    form: withBlank([]),
    multipart: withBlank([]),
    file: '',
    ...noSignIn(),
    pre: '',
    tests: '',
};

/** A tab that has just been opened from a file, and then had `typed` put in it. */
function tab(file: Partial<FileFields> = {}, typed: Partial<FileFields> = {}): OpenRequest {
    const opened = {...fields, ...file};
    return {
        ...opened, ...typed, id: 1, path: 'Shop/list-users.yaml', sending: false, note: '',
        snapshot: snapshot(opened), onDisk: contentOf(toSave(opened)),
    };
}
const file = (changes: Partial<FileFields> = {}) => toSave({...fields, ...changes});

const bearer = {auth: AuthType.Bearer};
/** A bearer token that was typed and saved: Go gives it with the file. */
const kept = {...bearer, token: 'typed'};

describe('follow', () => {
    it('does nothing while the file is as it was, whatever is in the tab', () => {
        expect(follow(tab(), file(), [])).toBe(Follow.Nothing);
        expect(follow(tab({}, {body: 'edited'}), file(), [])).toBe(Follow.Nothing);
        expect(follow(tab(kept), file(kept), [])).toBe(Follow.Nothing);
    });

    it('takes a changed file, unless the tab has edits', () => {
        const changed = file({url: 'https://api.test/people'});
        expect(follow(tab(), changed, [])).toBe(Follow.Take);
        expect(follow(tab({}, {body: 'edited'}), changed, [])).toBe(Follow.Wait);
    });

    it('takes a changed file with its saved secret', () => {
        expect(follow(tab(kept), file({...kept, url: 'https://api.test/people'}), [])).toBe(Follow.Take);
        expect(follow(tab(bearer), file(kept), [])).toBe(Follow.Take);
    });

    it('waits where the changed file would lose the secret', () => {
        const oauth = {auth: AuthType.OAuth2, tokenUrl: 'https://auth.test/token'};
        const cases = [
            // Go gives no secret with a file that sends it elsewhere
            {from: kept, to: {...bearer, url: 'https://other.test/users'}},
            {from: kept, to: {...bearer, token: '{{token}}'}},
            {from: kept, to: {auth: AuthType.Basic}},
            {from: {...oauth, clientSecret: 'typed'}, to: {...oauth, tokenUrl: 'https://other.test/token'}},
        ];
        for (const {from, to} of cases) expect(follow(tab(from), file(to), [])).toBe(Follow.Wait);
    });

    it('treats a secret not saved yet as any other edit', () => {
        const edited = tab(bearer, {token: 'typed'});
        expect(follow(edited, file({...bearer, url: 'https://api.test/people'}), [])).toBe(Follow.Wait);
        expect(follow(edited, undefined, [])).toBe(Follow.Unsave);
    });

    it('closes the tab of a deleted file, unless something would be lost', () => {
        expect(follow(tab(), undefined, [])).toBe(Follow.Close);
        expect(follow(tab({}, {body: 'edited'}), undefined, [])).toBe(Follow.Unsave);
        expect(follow(tab(kept), undefined, [])).toBe(Follow.Close); // its secret was deleted with it, or is still kept
    });

    it('leaves the tab of a file that cannot be read', () => {
        expect(follow(tab(), undefined, ['Shop/list-users.yaml: not a request'])).toBe(Follow.Nothing);
        expect(follow(tab(), undefined, ['Shop/other.yaml: not a request'])).toBe(Follow.Close);
    });
});
