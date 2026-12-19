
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
    /** The chosen one looks like a secondary button; the others are plain. 24px, not 28px. */
    solid?: boolean;
};
