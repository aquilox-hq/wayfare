import {describe, expect, it} from 'vitest';
import {Method} from '../lib/method';
import {withBlank} from '../lib/rows';
import {follow, Follow, taken} from './follow';
import {AuthType, BodyType, RawFormat, type OpenRequest} from './request';
import {contentOf, noSignIn, snapshot, toFile, type FileFields} from './saved';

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
        snapshot: snapshot(opened), onDisk: contentOf(toFile(opened)),
    };
}
const file = (changes: Partial<FileFields> = {}) => toFile({...fields, ...changes});

const bearer = {auth: AuthType.Bearer};
const typedToken = {token: 'typed'};

describe('follow', () => {
    it('does nothing while the file is as it was, whatever is in the tab', () => {
        expect(follow(tab(), file(), [])).toBe(Follow.Nothing);
        expect(follow(tab({}, {body: 'edited'}), file(), [])).toBe(Follow.Nothing);
        expect(follow(tab(bearer, typedToken), file(bearer), [])).toBe(Follow.Nothing);
    });

    it('takes a changed file, unless the tab has edits', () => {
        const changed = file({url: 'https://api.test/people'});
        expect(follow(tab(), changed, [])).toBe(Follow.Take);
        expect(follow(tab({}, {body: 'edited'}), changed, [])).toBe(Follow.Wait);
    });

    it('takes a changed file beside a typed secret that is still sent to the same server', () => {
        const changed = file({...bearer, url: 'https://api.test/people'});
        expect(follow(tab(bearer, typedToken), changed, [])).toBe(Follow.Take);
        expect(taken(tab(bearer, typedToken), changed)).toMatchObject({url: 'https://api.test/people', token: 'typed'});
    });

    it('waits, and drops the secret if the file is taken, where it would go elsewhere', () => {
        const oauth = {auth: AuthType.OAuth2, tokenUrl: 'https://auth.test/token'};
        const cases = [
            {from: bearer, typed: typedToken, to: {...bearer, url: 'https://other.test/users'}},
            {from: bearer, typed: typedToken, to: {...bearer, token: '{{token}}'}},
            {from: bearer, typed: typedToken, to: {auth: AuthType.Basic}},
            {from: oauth, typed: {clientSecret: 'typed'}, to: {...oauth, tokenUrl: 'https://other.test/token'}},
        ];
        for (const {from, typed, to} of cases) {
            expect(follow(tab(from, typed), file(to), [])).toBe(Follow.Wait);
            expect(JSON.stringify(taken(tab(from, typed), file(to)))).not.toContain('typed');
        }
    });

    it('closes the tab of a deleted file, unless something would be lost', () => {
        expect(follow(tab(), undefined, [])).toBe(Follow.Close);
        expect(follow(tab({}, {body: 'edited'}), undefined, [])).toBe(Follow.Unsave);
        expect(follow(tab(bearer, typedToken), undefined, [])).toBe(Follow.Unsave);
    });

    it('leaves the tab of a file that cannot be read', () => {
        expect(follow(tab(), undefined, ['Shop/list-users.yaml: not a request'])).toBe(Follow.Nothing);
        expect(follow(tab(), undefined, ['Shop/other.yaml: not a request'])).toBe(Follow.Close);
    });
});
