import {describe, expect, it} from 'vitest';
import {nearestSetting} from './inherit';

describe('nearestSetting', () => {
    const among = (...dirs: string[]) => (dir: string) => dirs.includes(dir);

    it('takes the folder before the collection', () => {
        expect(nearestSetting('c/f', among('c', 'c/f'))).toBe('c/f');
        expect(nearestSetting('c/f', among('c'))).toBe('c');
    });

    it('finds nothing where nothing is set', () => {
        expect(nearestSetting('c/f', among('other'))).toBeUndefined();
        expect(nearestSetting('', among('c'))).toBeUndefined();
    });
});
