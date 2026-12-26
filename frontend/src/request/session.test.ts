import {describe, expect, it} from 'vitest';
import type {Saved} from '../../bindings/wayfare/internal/store/storage';
import {reopened, stillWaiting} from './session';

const listed = (...paths: string[]) => paths.map((path) => ({path}) as Saved);
const kept = (active: number, ...paths: string[]) => ({active, tabs: paths.map((path) => ({path}))});
const readable = () => false;

describe('reopened', () => {
    it('opens the saved requests in the order of the tabs, and shows the same one', () => {
        const {open, active} = reopened(kept(1, 'Shop/b.yaml', 'Shop/a.yaml'), listed('Shop/a.yaml', 'Shop/b.yaml'), readable);
        expect(open.map(({path}) => path)).toEqual(['Shop/b.yaml', 'Shop/a.yaml']);
        expect(active).toBe(1);
    });

    it('leaves out a deleted one, and still shows the right tab', () => {
        const next = reopened(kept(1, 'Shop/gone.yaml', 'Shop/a.yaml'), listed('Shop/a.yaml'), readable);
        expect(next).toEqual({open: listed('Shop/a.yaml'), active: 0, unread: []});
    });

    it('sets apart one whose file cannot be read', () => {
        const next = reopened(kept(0, 'Shop/conflict.yaml'), [], () => true);
        expect(next).toEqual({open: [], active: 0, unread: [{path: 'Shop/conflict.yaml'}]});
    });

    it('shows the first if the one shown was not saved', () => {
        expect(reopened(kept(-1, 'Shop/a.yaml'), listed('Shop/a.yaml'), readable).active).toBe(0);
    });
});

describe('stillWaiting', () => {
    it('lets go of a tab once its file is open again', () => {
        const [a, b] = [{path: 'Shop/a.yaml'}, {path: 'Shop/b.yaml'}];
        expect(stillWaiting([a, b], [b])).toEqual([a]);
    });
});
