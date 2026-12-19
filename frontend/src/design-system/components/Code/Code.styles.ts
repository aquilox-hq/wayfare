import {tagHighlighter, tags} from "@lezer/highlight";

// The colours of CodeEditor, as classes: written out in full for Tailwind.
export const colours = tagHighlighter([
    {tag: tags.propertyName, class: 'text-info'},
    {tag: tags.string, class: 'text-success'},
    {tag: tags.number, class: 'text-warning'},
    {tag: [tags.bool, tags.null, tags.keyword], class: 'text-method-patch'},
    {tag: tags.comment, class: 'text-faint'},
]);
