import {describe, expect, it} from 'vitest';
import {readNotes} from './releaseNotes';

const [ours] = Object.values(import.meta.glob<string>('../../../.github/release-notes.md', {query: '?raw', import: 'default', eager: true}));

describe('readNotes', () => {
    it('reads the title and what is new, up to the next heading', () => {
        const notes = readNotes('# Agents and themes\n\nAn app.\n\n## New since 1.0.0\n\n- **Agents.** They can `send`.\n- **Tabs**, and more.\n\n## Downloads\n\n- A file');
        expect(notes).toEqual({
            title: 'Agents and themes',
            heading: 'New since 1.0.0',
            news: [
                {title: 'Agents.', text: [{text: 'They can '}, {text: 'send', code: true}, {text: '.'}]},
                {text: [{text: 'Tabs', bold: true}, {text: ', and more.'}]},
            ],
        });
    });

    it('follows links as GitHub does, and only to web pages', () => {
        const urls = readNotes('## New since 1.0.0\n- [a](../../blob/main/docs/mcp.md) [b](https://example.com/) [c](javascript:void) [d](file:///etc/hosts)').news[0].text.filter(({text}) => text.trim()).map(({url}) => url);
        expect(urls).toEqual(['https://github.com/aquilox-hq/wayfare/blob/main/docs/mcp.md', 'https://example.com/', undefined, undefined]);
    });

    it('gives nothing for notes that are missing or written in another way', () => {
        const nothing = {title: '', heading: '', news: []};
        expect(readNotes('')).toEqual(nothing);
        expect(readNotes('Wayfare 1.1\n\n# Not the first line\n<script>')).toEqual(nothing);
    });

    it('can read the notes of the next release', () => {
        const notes = readNotes(ours);
        expect(notes.title, 'the first line is "# " and a title').not.toBe('');
        expect(notes.news.length, 'a list under "## New since …"').toBeGreaterThan(0);
    });
});
