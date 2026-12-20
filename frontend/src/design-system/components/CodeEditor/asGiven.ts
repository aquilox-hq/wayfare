// What is copied out of a read-only editor is the text it was given, not the
// rows it draws (lines.ts).
import {Facet} from "@codemirror/state";
import {EditorView} from "@codemirror/view";
import {type Drawn, givenLine, givenSlice} from "./lines";

/** How a state's text is drawn, asked each time, as it changes as more is added. */
const drawnBy = Facet.define<() => Drawn, (() => Drawn) | undefined>({combine: (values) => values[0]});

export const asGiven = (drawn: () => Drawn) => [
    drawnBy.of(drawn),
    EditorView.clipboardOutputFilter.of((_, state) => {
        const {main} = state.selection;
        // with nothing selected, CodeMirror copies the line
        return main.empty ? givenLine(drawn(), main.from) : givenSlice(drawn(), main.from, main.to);
    }),
];

/** The text selected in the editor at or around an element, as it was given; "" with none. */
export function selectedText(element: HTMLElement): string {
    const view = EditorView.findFromDOM(element);
    if (!view) return '';
    const {from, to} = view.state.selection.main;
    const drawn = view.state.facet(drawnBy);
    return drawn ? givenSlice(drawn(), from, to) : view.state.sliceDoc(from, to);
}
