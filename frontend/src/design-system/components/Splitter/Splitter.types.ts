
export type SplitterProps = {
    label: string;
    min: number;
    max?: number;
    /** Width the other side always keeps. */
    reserve: number;
    onResize: (width: number) => void;
    onReset: () => void;
};
