import type {JSX} from "@solidjs/web";

export type ThemeChoice = 'System' | 'Dark' | 'Light';

export type ThemeCardsProps = {
    /** Names the group; must be unique on the screen. */
    name: string;
    label: string;
    value: ThemeChoice;
    onChange: (value: ThemeChoice) => void;
    /** The palette (a `data-theme`: `dark`, or the id of an installed theme) the Dark card is drawn in, and System's left half. */
    darkPalette: string;
    /** The palette the Light card is drawn in, and System's right half. */
    lightPalette: string;
    /**
     * What sits under a card in place of its name, such as a picker of its palette.
     * Undefined for a card that shows its name.
     */
    below?: (choice: ThemeChoice) => JSX.Element | undefined;
};
