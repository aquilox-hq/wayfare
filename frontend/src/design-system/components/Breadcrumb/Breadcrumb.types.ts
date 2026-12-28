
export type BreadcrumbProps = {
    steps: string[];
    /** Something to say of the last step, in faint text after it, and the part of it that counts, in bold. */
    note?: {text: string; strong: string};
    class?: string;
};
