import {closeBrackets, closeBracketsKeymap} from "@codemirror/autocomplete";
import {defaultKeymap, history, historyKeymap, indentWithTab} from "@codemirror/commands";
import {javascript} from "@codemirror/lang-javascript";
import {json} from "@codemirror/lang-json";
import {
    bracketMatching, ensureSyntaxTree, foldable, foldEffect, foldGutter, foldKeymap, indentOnInput, indentRange, indentUnit, syntaxHighlighting, unfoldAll,
} from "@codemirror/language";
import {linter} from "@codemirror/lint";
import {Compartment, EditorState, type StateEffect} from "@codemirror/state";
import {drawSelection, EditorView, highlightActiveLine, highlightActiveLineGutter, keymap, lineNumbers, placeholder} from "@codemirror/view";
import {createEffect, createMemo, onSettled} from "solid-js";
import {markup} from "./markupLanguage";
import {variables} from "./variables";
import {found, setFound} from "./found";
import {asGiven} from "./asGiven";
import {asItIs, draw, type Drawn, shownAt} from "./lines";
import type {CodeLanguage, CodeCheck, CodeEditorProps} from "./CodeEditor.types";
import {look, quiet, bare, colours} from "./CodeEditor.styles";

const PARSE_LIMIT = 1000; // ms spent reading a long text before folding it

function collapse(view: EditorView) {
    ensureSyntaxTree(view.state, view.state.doc.length, PARSE_LIMIT);
    view.dispatch({}); // takes up what was just read
    const {doc} = view.state;
    const effects: StateEffect<unknown>[] = [];
    // from the second line: folding the first would hide everything
    for (let number = 2; number <= doc.lines; number++) {
        const line = doc.line(number);
        const range = foldable(view.state, line.from, line.to);
        if (!range) continue;
        effects.push(foldEffect.of(range));
        number = doc.lineAt(range.to).number;
    }
    view.dispatch({effects});
}

const forLanguage = (language: CodeLanguage, check?: CodeCheck) => [
    language === 'json' ? json() : language === 'javascript' ? javascript() : language === 'markup' ? markup : [],
    check ? linter((view) => {
        const problem = check(view.state.doc.toString());
        if (!problem) return [];
        const from = Math.max(0, Math.min(problem.at, view.state.doc.length - 1));
        return [{from, to: Math.min(from + 1, view.state.doc.length), severity: 'error', message: problem.message}];
    }) : [],
];

/**
 * A code editor. Each `docKey` keeps its own text, cursor, folds and undo
 * history. Tab indents; Escape then Tab moves on to the next control.
 * With `readOnly` it shows text: long lines wrap and Tab moves on at once, and
 * a line too long to draw is broken into rows (lines.ts).
 * `wrap` does the same for long lines in one that is edited.
 */
export function CodeEditor(props: CodeEditorProps) {
    let host!: HTMLDivElement;
    let view: EditorView | undefined;
    let shown: {key: number; language: CodeLanguage} | undefined;
    const states = new Map<number, EditorState>();
    const mode = new Compartment();
    // the variables' names, kept apart so that they can change without starting the text again
    const named = new Compartment();
    let shownNames: string | undefined;
    // what the editor holds, kept to move places between it and `value`
    let drawn: Drawn = asItIs('');
    // only a read-only text is drawn other than as it is: an edited one is the user's
    const drawing = createMemo(() => (props.readOnly ? draw(props.value) : asItIs(props.value)));

    const create = (doc: string, label: string, hint: string, readOnly: boolean) => EditorState.create({
        doc,
        extensions: [
            lineNumbers(),
            foldGutter(),
            found,
            drawSelection(),
            readOnly
                ? [EditorState.readOnly.of(true), EditorView.lineWrapping, keymap.of([...defaultKeymap, ...foldKeymap]), bare, asGiven(() => drawn)]
                : [
                    highlightActiveLine(),
                    highlightActiveLineGutter(),
                    history(),
                    indentUnit.of('  '),
                    indentOnInput(),
                    bracketMatching(),
                    closeBrackets(),
                    props.wrap ? EditorView.lineWrapping : [],
                    // listed before `look`, so that its focus rule wins
                    props.quietFocus ? quiet : [],
                    keymap.of([...closeBracketsKeymap, ...defaultKeymap, ...historyKeymap, ...foldKeymap, indentWithTab]),
                ],
            syntaxHighlighting(colours),
            look,
            placeholder(hint),
            EditorView.contentAttributes.of({'aria-label': label}),
            EditorView.updateListener.of((update) => {
                if (update.docChanged) props.onChange?.(update.state.doc.toString());
            }),
            mode.of([]),
            named.of([]),
        ],
    });

    createEffect(
        () => ({key: props.docKey, drawn: drawing(), language: props.language, check: props.check, label: props.label, hint: props.placeholder ?? '', readOnly: props.readOnly ?? false, names: props.variables}),
        (next) => {
            drawn = next.drawn;
            const value = drawn.text;
            const fresh = () => create(value, next.label, next.hint, next.readOnly);
            view ??= new EditorView({parent: host, state: fresh()});
            // Text that is only read starts again when it changes: nothing in it is worth keeping.
            // Unless more was added at its end, as when a body is read a page at a time:
            // that is added, so that the place it is read at stays.
            const doc = view.state.doc.toString();
            const added = next.readOnly && shown?.key === next.key && shown.language === next.language && value.length > doc.length && value.startsWith(doc);
            if (added) {
                view.dispatch({changes: {from: doc.length, insert: value.slice(doc.length)}});
                return;
            }
            const replaced = shown?.key !== next.key || (next.readOnly && doc !== value);
            if (replaced && shown) {
                if (!next.readOnly) states.set(shown.key, view.state);
                view.setState((!next.readOnly && states.get(next.key)) || fresh());
                if (next.readOnly) view.scrollDOM.scrollTop = 0;
            }
            if (replaced || shown?.language !== next.language) {
                view.dispatch({effects: mode.reconfigure(forLanguage(next.language, next.check))});
                shown = {key: next.key, language: next.language};
            }
            // A text kept from before has the names it had then. Reconfigured only when they
            // change, as doing so closes the list of suggestions.
            const names = next.readOnly || !next.names ? undefined : next.names.join('\n');
            if (replaced || names !== shownNames) {
                view.dispatch({effects: named.reconfigure(names === undefined ? [] : variables(next.names!))});
                shownNames = names;
            }
            // Changed from outside, for example by Format: an edit that can be undone.
            if (!next.readOnly && view.state.doc.toString() !== value) {
                view.dispatch({changes: {from: 0, to: view.state.doc.length, insert: value}});
            }
        },
    );

    onSettled(() => {
        props.controls?.({
            collapse: () => view && collapse(view),
            expand: () => view && unfoldAll(view),
            format: () => view?.dispatch({changes: indentRange(view.state, 0, view.state.doc.length)}),
            focus: () => view?.focus(),
            mark: (ranges, current) => view?.dispatch({
                effects: setFound.of({ranges: ranges.map((r) => ({from: shownAt(drawn, r.from), to: shownAt(drawn, r.to)})), current}),
            }),
            reveal: (from, to) => {
                if (!view || shownAt(drawn, to) > view.state.doc.length) return false;
                view.dispatch({effects: EditorView.scrollIntoView(shownAt(drawn, from), {y: 'center'})});
                return true;
            },
        });
        return () => view?.destroy();
    });

    return <div ref={host} class={['min-h-0', props.dense ? 'type-code-sm' : 'type-code', props.class]}/>;
}
