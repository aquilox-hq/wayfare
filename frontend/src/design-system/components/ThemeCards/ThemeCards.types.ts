export type ThemeChoice = 'System' | 'Dark' | 'Light';

export type ThemeCardsProps = {
    /** Names the group; must be unique on the screen. */
    name: string;
    label: string;
    value: ThemeChoice;
    onChange: (value: ThemeChoice) => void;
};
