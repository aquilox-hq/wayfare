import {EditorState} from "@codemirror/state";
import {EditorView} from "@codemirror/view";
import {describe, expect, it} from "vitest";
import {asGiven} from "./asGiven";
import {draw} from "./lines";

/** What CodeMirror would copy of a selection in the rows. */
function copied(given: string, anchor: number, head: number) {
    const drawn = draw(given, 4);
    const state = EditorState.create({doc: drawn.text, selection: {anchor, head}, extensions: asGiven(() => drawn)});
    const [filter] = state.facet(EditorView.clipboardOutputFilter);
    return filter(state.sliceDoc(Math.min(anchor, head), Math.max(anchor, head)), state);
}

describe('asGiven', () => {
    it('copies a selection across rows as the text was given', () => {
        expect(copied('abcdefghij', 2, 8)).toBe('cdefg');
    });

    it('copies the whole line with nothing selected', () => {
        expect(copied('abcdefghij\nx', 6, 6)).toBe('abcdefghij');
    });
});
