import {beforeEach, describe, expect, it, vi} from 'vitest';
import type {Session, Tab} from '../../bindings/wayfare/internal/store/session';
import type {Saved} from '../../bindings/wayfare/internal/store/storage';
import {Method} from '../lib/method';
import {withBlank} from '../lib/rows';
import {BodyType, RawFormat} from './request';
import {noSignIn, toFile} from './saved';

const emptyRequest = toFile({
    name: 'One', method: Method.Get, url: '', params: withBlank([]), headers: withBlank([]), body: '', bodyType: BodyType.None,
    rawFormat: RawFormat.Text, form: withBlank([]), multipart: withBlank([]), file: '', ...noSignIn(), pre: '', tests: '',
});

// The client's build: Node is given the server's, in which effects do not run.
vi.mock('solid-js', () => vi.importActual('../../node_modules/solid-js/dist/solid.dev.js'));

// Go, and the listing of saved requests, as each test sets them
const go = vi.hoisted(() => ({
    Load: vi.fn<() => Promise<Session>>(),
    Save: vi.fn<(session: Session) => Promise<void>>(),
}));
const listing = vi.hoisted(() => ({error: '', problems: [] as string[], requests: [] as Saved[]}));
vi.mock('../../bindings/wayfare/internal/services/session', () => ({SessionService: go}));
vi.mock('../collections/collections', () => ({
    library: () => ({requests: listing.requests, problems: listing.problems, signIns: {}}),
    libraryError: () => listing.error,
    libraryLoading: () => false,
    currentCollection: () => 'Shop',
}));
vi.mock('../settings/settings', () => ({settings: () => ({})}));

const tab = (path: string): Tab => ({path});
const saved = (path: string) => ({path, collection: 'Shop', folder: '', request: emptyRequest}) as Saved;
const lastSaved = () => go.Save.mock.lastCall?.[0];

/** Start the app anew, with these tabs kept from the last time; `meanwhile` is done before they open. */
async function start(tabs: Tab[], meanwhile: (store: typeof import('./store')) => void = () => {}) {
    go.Load.mockResolvedValue({tabs, active: 0});
    const keeping = await import('./keeping');
    const store = await import('./store');
    keeping.openSession();
    meanwhile(store);
    // the first write comes by itself, a second after the tabs are opened
    await vi.advanceTimersByTimeAsync(2000);
    return {...keeping, ...store};
}

beforeEach(() => {
    vi.resetModules();
    vi.useFakeTimers();
    go.Save.mockReset().mockResolvedValue(undefined);
    Object.assign(listing, {error: '', problems: [], requests: []});
});

describe('tabs whose files are not listed', () => {
    it('stay kept if the file or its folder cannot be read, and go if it was deleted', async () => {
        listing.problems = ['Shop/conflict.yaml: not valid', 'Shop/Locked: permission denied'];
        await start([tab('Shop/conflict.yaml'), tab('Shop/Locked/a.yaml'), tab('Shop/deleted.yaml')]);
        expect(lastSaved()?.tabs?.map(({path}) => path)).toEqual(['Shop/conflict.yaml', 'Shop/Locked/a.yaml']);
    });

    it('all stay kept if the listing failed', async () => {
        listing.error = 'Saved requests could not be loaded.';
        await start([tab('Shop/a.yaml'), tab('Shop/b.yaml')]);
        expect(lastSaved()?.tabs).toHaveLength(2);
    });
});

describe('what is done before the tabs are open again', () => {
    const [a, b] = [saved('Shop/a.yaml'), saved('Shop/b.yaml')];
    beforeEach(() => { listing.requests = [a, b]; });

    it('stays shown, and a request opened by then has one tab', async () => {
        const {state} = await start([tab(a.path), tab(b.path)], ({openSaved}) => openSaved(b));
        expect(state.open.map(({path}) => path)).toEqual([a.path, b.path]);
        expect(state.open.find(({id}) => id === state.activeId)?.path).toBe(b.path);
    });

    it('leaves a tab shown when the one that was is empty, and goes', async () => {
        const {state} = await start([tab(a.path)], ({edit, openNew}) => {
            edit((request) => { request.url = 'https://begun.test'; });
            openNew();
        });
        expect(state.open.map(({path, url}) => path ?? url)).toEqual([a.path, 'https://begun.test']);
        expect(state.open.find(({id}) => id === state.activeId)?.path).toBe(a.path);
    });
});

describe('what is kept', () => {
    it('is the saved requests that are open, and nothing that is not saved', async () => {
        const {edit, keepNow, openSaved} = await start([]);
        edit((request) => { request.url = 'https://unsaved.test'; });
        openSaved(saved('Shop/a.yaml'));
        edit((request) => { request.url = 'https://edited.test'; });
        await keepNow();
        expect(lastSaved()).toEqual({tabs: [tab('Shop/a.yaml')], active: 0});
    });
});

describe('a write that fails', () => {
    it('is tried again when the app quits, with nothing changed since', async () => {
        const {openSaved, keepNow, keepingFailed, unkept} = await start([]);
        go.Save.mockRejectedValue(new Error('disk full'));
        openSaved(saved('Shop/a.yaml'));
        await keepNow();
        expect([keepingFailed(), unkept()]).toEqual([true, true]);

        go.Save.mockReset().mockResolvedValue(undefined);
        await keepNow();
        expect(lastSaved()?.tabs).toEqual([tab('Shop/a.yaml')]);
        expect([keepingFailed(), unkept()]).toEqual([false, false]);
    });

    it('does not take the place of a newer change', async () => {
        const {openSaved, keepNow} = await start([]);
        let fail = (_: Error) => {};
        go.Save.mockReset().mockImplementationOnce(() => new Promise((_, reject) => { fail = reject; })).mockResolvedValue(undefined);
        openSaved(saved('Shop/a.yaml'));
        const first = keepNow();
        openSaved(saved('Shop/b.yaml'));
        const second = keepNow();
        fail(new Error('disk full'));
        await Promise.all([first, second]);
        expect(go.Save).toHaveBeenCalledTimes(2);
        expect(lastSaved()?.tabs).toEqual([tab('Shop/a.yaml'), tab('Shop/b.yaml')]);
    });
});
