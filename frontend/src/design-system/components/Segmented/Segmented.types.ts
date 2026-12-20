
export type SegmentedProps<T extends string> = {
    /** Names the group; must be unique on the screen. */
    name: string;
    label: string;
    value: T;
    options: T[];
    onChange: (value: T) => void;
    disabled?: boolean;
    /** One bordered control, for two or three short choices in a toolbar. */
    grouped?: boolean;
    /** A grouped control 24px high, not 28px, for a thin bar. */
    size?: 'sm';
    /** The chosen one looks like a secondary button; the others are plain. 24px, not 28px. */
    solid?: boolean;
};
