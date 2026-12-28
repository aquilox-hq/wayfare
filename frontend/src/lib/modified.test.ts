import {expect, test} from "vitest";
import {ModifiedBy} from "../../bindings/wayfare/internal/store/storage";
import {ago} from "./format";
import {modifiedText} from "./modified";

const now = new Date(2026, 11, 28, 15, 0).getTime();
const before = (minutes: number) => now - minutes * 60_000;

test('ago says how long ago a moment was', () => {
    expect(ago(before(-1), now)).toBe('just now');
    expect(ago(before(0.9), now)).toBe('just now');
    expect(ago(before(1), now)).toBe('1 min ago');
    expect(ago(before(59.9), now)).toBe('59 min ago');
    expect(ago(before(60), now)).toBe('1 h ago');
    expect(ago(before(14 * 60), now)).toBe('14 h ago');
    expect(ago(before(16 * 60), now)).toBe('yesterday');
    expect(ago(before(3 * 24 * 60), now)).toMatch(/^on .*2026/);
});

test('modifiedText names who it was, unless it was the user, and when', () => {
    const at = before(5);
    expect(modifiedText({by: ModifiedBy.ByUser, agent: '', at}, now)).toEqual({text: 'Last modified', strong: '5 min ago'});
    expect(modifiedText({by: ModifiedBy.ByAgent, agent: 'Some Agent', at}, now)).toEqual({text: 'Last modified by Some Agent', strong: '5 min ago'});
    expect(modifiedText({by: ModifiedBy.ByOutside, agent: '', at: now}, now)).toEqual({text: 'Changed outside Wayfare', strong: 'Just now'});
});
