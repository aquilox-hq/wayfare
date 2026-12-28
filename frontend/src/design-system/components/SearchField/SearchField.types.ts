export type SearchFieldProps = {
    /** Says what it searches, as its placeholder and to a screen reader. */
    label: string;
    value: string;
    onInput: (value: string) => void;
    ref?: (field: HTMLInputElement) => void;
};
