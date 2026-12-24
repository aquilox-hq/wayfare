import {beforeEach, describe, expect, it, vi} from 'vitest';
import {onEscape} from './escape';

const press = (key: string, isComposing = false) => {
    const event = Object.assign(new Event('keydown', {cancelable: true}), {key, isComposing});
    document.dispatchEvent(event);
    return event;
};

describe('onEscape', () => {
    beforeEach(() => { vi.stubGlobal('document', new EventTarget()); });

    it('closes the popup, and keeps the key from what is around it', () => {
        const close = vi.fn();
        const end = onEscape(close);
        expect(press('Escape').defaultPrevented).toBe(true);
        expect(close).toHaveBeenCalledTimes(1);
        end();
    });

    it('closes the newest one first', () => {
        const closed: string[] = [];
        const endFirst = onEscape(() => { closed.push('first'); endFirst(); });
        const endSecond = onEscape(() => { closed.push('second'); endSecond(); });
        press('Escape');
        press('Escape');
        expect(closed).toEqual(['second', 'first']);
    });

    it('leaves other keys, a word being composed, and Escape with nothing open', () => {
        const close = vi.fn();
        const end = onEscape(close);
        expect(press('a').defaultPrevented).toBe(false);
        expect(press('Escape', true).defaultPrevented).toBe(false);
        end();
        expect(press('Escape').defaultPrevented).toBe(false);
        expect(close).not.toHaveBeenCalled();
    });
});
