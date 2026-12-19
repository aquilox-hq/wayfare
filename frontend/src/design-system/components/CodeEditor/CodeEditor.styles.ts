import {HighlightStyle} from "@codemirror/language";
import {EditorView} from "@codemirror/view";
import {tags} from "@lezer/highlight";

// Colours are the tokens, so the editor follows the theme by itself.
export const look = EditorView.theme({
    '&': {height: '100%', backgroundColor: 'var(--field)', border: '1px solid color-mix(in srgb, var(--border-strong) 50%, transparent)', borderRadius: 'var(--radius-md)'},
    '&.cm-focused': {
        outline: '1px solid color-mix(in srgb, var(--accent) 45%, var(--border-strong))',
        outlineOffset: '-1px',
        boxShadow: '0 0 0 2px color-mix(in srgb, var(--accent-wash) 55%, transparent)',
    },
    '.cm-scroller': {fontFamily: 'inherit', lineHeight: 'inherit'},
    // the app's chrome cannot be selected; the editor's text must be
    '.cm-content': {padding: '8px 0', caretColor: 'var(--text)', userSelect: 'text', WebkitUserSelect: 'text'},
    '.cm-foldGutter .cm-gutterElement': {cursor: 'pointer', padding: '0 2px'},
    '.cm-foldPlaceholder': {backgroundColor: 'var(--selected)', color: 'var(--text-muted)', border: 'none', padding: '0 6px'},
    '.cm-cursor': {borderLeftColor: 'var(--text)'},
    '.cm-gutters': {backgroundColor: 'transparent', color: 'var(--text-faint)', border: 'none'},
    '.cm-activeLine': {backgroundColor: 'color-mix(in srgb, var(--selected) 50%, transparent)'},
    '.cm-activeLineGutter': {backgroundColor: 'transparent', color: 'var(--text-muted)'},
    '&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground, .cm-selectionBackground': {backgroundColor: 'color-mix(in srgb, var(--accent) 30%, transparent)'},
    '&.cm-focused .cm-matchingBracket': {backgroundColor: 'var(--accent-wash)', outline: '1px solid var(--accent)'},
    '.cm-placeholder': {color: 'var(--text-faint)'},
    // a {{variable}}, as in the UrlField; the colours of what it is written in give way to it
    '.cm-variable, .cm-variable *': {color: 'var(--accent)'},
    '.cm-variable': {backgroundColor: 'var(--accent-wash)', borderRadius: 'var(--radius-xs)', boxShadow: '0 0 0 2px var(--accent-wash)'},
    '.cm-variable-unknown, .cm-variable-unknown *': {color: 'var(--danger)'},
    '.cm-variable-unknown': {
        backgroundColor: 'var(--danger-wash)', boxShadow: 'none',
        textDecoration: 'underline wavy', textUnderlineOffset: '4px',
    },
    // a search's hits, and the one it is at
    '.cm-found': {backgroundColor: 'color-mix(in srgb, var(--warning) 22%, transparent)', borderRadius: 'var(--radius-xs)'},
    '.cm-found-current': {backgroundColor: 'color-mix(in srgb, var(--warning) 45%, transparent)', outline: '1px solid var(--warning)'},
    // what Tab would write, not yet in the text
    '.cm-variable-ghost': {color: 'var(--text-faint)'},
    // the names suggested, as a Floating of `option` rows
    '.cm-tooltip.cm-tooltip-autocomplete': {borderRadius: 'var(--radius-md)', padding: '4px', minWidth: '192px'},
    '.cm-tooltip.cm-tooltip-autocomplete > ul': {fontFamily: 'inherit', maxHeight: 'none'},
    '.cm-tooltip.cm-tooltip-autocomplete > ul > li': {height: 'var(--size-cell)', display: 'flex', alignItems: 'center', padding: '0 8px', borderRadius: 'var(--radius-sm)', color: 'var(--text-muted)'},
    '.cm-tooltip.cm-tooltip-autocomplete > ul > li:hover': {backgroundColor: 'var(--row-hover)'},
    '.cm-tooltip.cm-tooltip-autocomplete > ul > li[aria-selected]': {backgroundColor: 'var(--selected)', color: 'var(--text)'},
    '.cm-tooltip': {backgroundColor: 'var(--raised)', color: 'var(--text)', border: '1px solid var(--border-strong)', borderRadius: 'var(--radius-sm)'},
});

// For an editor with attached tabs: focus shows as the border at full strength, which the
// selected tab's border matches, in place of an accent outline that would leave the tab out.
export const quiet = EditorView.theme({
    '&.cm-focused': {outline: 'none', boxShadow: 'none', borderColor: 'var(--border-strong)'},
});

// For text that is only read: it fills its pane, with no box of its own.
export const bare = EditorView.theme({
    '&': {backgroundColor: 'transparent', border: 'none', borderRadius: '0'},
    // It still takes the focus, for selecting and copying, but shows no sign of it.
    '&.cm-focused': {outline: 'none', boxShadow: 'none'},
    '.cm-cursorLayer': {display: 'none'},
    // softer than text being written: there may be a whole screen of it
    '.cm-content': {color: 'var(--text-muted)'},
});

export const colours = HighlightStyle.define([
    {tag: tags.propertyName, color: 'var(--info)'},
    {tag: tags.string, color: 'var(--success)'},
    {tag: tags.number, color: 'var(--warning)'},
    {tag: [tags.bool, tags.null, tags.keyword], color: 'var(--method-patch)'},
    // markup
    {tag: tags.tagName, color: 'var(--info)'},
    {tag: tags.attributeName, color: 'var(--warning)'},
    {tag: [tags.comment, tags.meta], color: 'var(--text-faint)'},
]);
