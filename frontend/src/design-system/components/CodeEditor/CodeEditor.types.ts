
export type CodeLanguage = 'json' | 'javascript' | 'markup' | 'text';
/** Finds what is wrong with the text, if anything, to underline it. */
export type CodeCheck = (text: string) => {at: number; message: string} | undefined;

/** What can be asked of an editor from outside. */
export type CodeControls = {
    /** Fold what is inside the outermost object or array, to show its shape. */
    collapse: () => void;
    expand: () => void;
    /** Indent every line by the rules of the language; it does not move text between lines. */
    format: () => void;
    /** Puts the focus in the text. */
    focus: () => void;
    /** Marks a search's hits in `value`, in UTF-16 units, the current one apart (-1 for none). */
    mark: (ranges: {from: number; to: number}[], current: number) => void;
    /** Scrolls a part of `value` to the middle, in UTF-16 units as JavaScript counts a string. False if the text does not reach it yet. */
    reveal: (from: number, to: number) => boolean;
};

export type CodeEditorProps = {
    label: string;
    docKey: number;
    value: string;
    language: CodeLanguage;
    check?: CodeCheck;
    placeholder?: string;
    onChange?: (value: string) => void;
    /** Fixed for the life of the editor. */
    readOnly?: boolean;
    /** Wraps long lines, so that only the vertical scroll is left. Fixed for the life of the editor; a read-only editor always wraps. */
    wrap?: boolean;
    /** The names of the variables that have a value: each `{{name}}` is coloured as in the URL, and typing `{{` suggests them. Not for one that is only read. */
    variables?: string[];
    controls?: (controls: CodeControls) => void;
    /** Shows the focus as its border at full strength, not the accent outline: for the editor under attached `Tabs`. Fixed for the life of the editor. */
    quietFocus?: boolean;
    /** Sets it in `code-sm`, not `code`, for a box in a dense log such as the console's. */
    dense?: boolean;
    class?: string;
};
