import {type Range, StateEffect, StateField} from "@codemirror/state";
import {Decoration, type DecorationSet, EditorView} from "@codemirror/view";

/** A search's hits in the text, and which one is current (-1 for none). */
export type Found = {ranges: {from: number; to: number}[]; current: number};

const match = Decoration.mark({class: 'cm-found'});
const currentMatch = Decoration.mark({class: 'cm-found cm-found-current'});

/** Gives the editor a search's hits to mark. */
export const setFound = StateEffect.define<Found>();

/**
 * The hits of a search made outside the editor, marked in its text, the current
 * one apart. A hit past the end of the text, not read yet, is left out until it is.
 */
export const found = StateField.define<DecorationSet>({
    create: () => Decoration.none,
    update(marks, tr) {
        let next = marks.map(tr.changes);
        for (const effect of tr.effects) {
            if (!effect.is(setFound)) continue;
            const length = tr.state.doc.length;
            const ranges: Range<Decoration>[] = [];
            effect.value.ranges.forEach((r, i) => {
                if (r.to <= length && r.from < r.to) ranges.push((i === effect.value.current ? currentMatch : match).range(r.from, r.to));
            });
            next = Decoration.set(ranges, true);
        }
        return next;
    },
    provide: (field) => EditorView.decorations.from(field),
});
