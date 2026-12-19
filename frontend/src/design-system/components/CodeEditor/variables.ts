import {acceptCompletion, autocompletion, completionStatus, pickedCompletion, selectedCompletion, type Completion, type CompletionContext} from "@codemirror/autocomplete";
import {Prec, type EditorState} from "@codemirror/state";
import {Decoration, type DecorationSet, type EditorView, keymap, MatchDecorator, ViewPlugin, type ViewUpdate, WidgetType} from "@codemirror/view";
import {completion, ghostText, MAX_SUGGESTIONS, matchingNames, typedName} from "../../../lib/variables";

// {{variables}} in the editor, as in the URL bar: each is a chip, one with no value
// is marked as a mistake, typing `{{` suggests names, and the chosen one is
// previewed in grey at the caret. The rules are lib/variables', the editor's
// own fields use the same ones.

const known = Decoration.mark({class: 'cm-variable'});
const unknown = Decoration.mark({class: 'cm-variable cm-variable-unknown'});

function chips(names: string[]) {
    const matcher = new MatchDecorator({
        regexp: /\{\{[^{}]*\}\}/g,
        decoration: (match) => (names.includes(match[0].slice(2, -2).trim()) ? known : unknown),
    });
    return ViewPlugin.fromClass(
        class {
            decorations: DecorationSet;
            constructor(view: EditorView) { this.decorations = matcher.createDeco(view); }
            update(update: ViewUpdate) { this.decorations = matcher.updateDeco(update, this.decorations); }
        },
        {decorations: (plugin) => plugin.decorations},
    );
}

/** The line holding the caret, and where the caret is in it. */
function atCaret(state: EditorState) {
    const head = state.selection.main.head;
    const line = state.doc.lineAt(head);
    return {line, caret: head - line.from};
}

/** Writes the chosen name in place of what was typed, and its `}}` if it has none. */
function accept(view: EditorView, chosen: Completion) {
    const {line, caret} = atCaret(view.state);
    const {from, to, insert} = completion(line.text, caret, chosen.label);
    view.dispatch({
        changes: {from: line.from + from, to: line.from + to, insert},
        selection: {anchor: line.from + from + insert.length},
        annotations: pickedCompletion.of(chosen),
        userEvent: 'input.complete',
    });
}

function suggest(names: string[]) {
    return (context: CompletionContext) => {
        const {line, caret} = atCaret(context.state);
        const typed = typedName(line.text, caret);
        if (typed === undefined) return null;
        const options = matchingNames(names, typed).map((label): Completion => ({label, apply: accept}));
        // our order and our matching, not the editor's own
        return options.length ? {from: context.pos - typed.length, options, filter: false} : null;
    };
}

class Ghost extends WidgetType {
    constructor(readonly text: string) { super(); }
    eq(other: Ghost) { return other.text === this.text; }
    toDOM() {
        const span = document.createElement('span');
        span.className = 'cm-variable-ghost';
        span.textContent = this.text;
        return span;
    }
}

function ghostAt(state: EditorState): DecorationSet {
    const chosen = completionStatus(state) === 'active' ? selectedCompletion(state) : null;
    if (!chosen || !state.selection.main.empty) return Decoration.none;
    const {line, caret} = atCaret(state);
    const text = ghostText(line.text, caret, chosen.label);
    return text ? Decoration.set([Decoration.widget({widget: new Ghost(text), side: 1}).range(state.selection.main.head)]) : Decoration.none;
}

const ghost = ViewPlugin.fromClass(
    class {
        decorations: DecorationSet;
        constructor(view: EditorView) { this.decorations = ghostAt(view.state); }
        update(update: ViewUpdate) { this.decorations = ghostAt(update.state); }
    },
    {decorations: (plugin) => plugin.decorations},
);

/** What an editor needs to take `{{variables}}`, with the names that have a value. */
export function variables(names: string[]) {
    return [
        chips(names),
        autocompletion({override: [suggest(names)], maxRenderedOptions: MAX_SUGGESTIONS, icons: false}),
        // Tab takes the chosen name while the list is open, and indents otherwise; Enter takes it too, by the list's own keys
        Prec.highest(keymap.of([{key: 'Tab', run: acceptCompletion}])),
        ghost,
    ];
}
