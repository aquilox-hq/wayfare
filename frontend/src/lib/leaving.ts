// What closing the app would lose, said before it is lost.

/** What would be lost. */
export type Losses = {
    /** Tabs with unsaved work. */
    unsaved: number;
    /** Tabs with a typed token, password or key, which no file ever holds. */
    secrets: number;
    /** A test run is going. */
    running: boolean;
    /** Which tabs are open could not be written to disk. */
    tabs: boolean;
};

const tabs = (count: number, one: string, more: string) => (count === 1 ? `1 tab ${one}` : `${count} tabs ${more}`);

/** The question's text, or '' if nothing would be lost. `leaving` is "Quitting" or "Restarting". */
export function leavingLoses(losses: Losses, leaving: string): string {
    const lost: string[] = [];
    if (losses.unsaved) lost.push(`${tabs(losses.unsaved, 'has', 'have')} unsaved changes. ${leaving} discards them.`);
    if (losses.secrets) lost.push(`${tabs(losses.secrets, 'has', 'have')} a typed token, password or key, which is never kept. ${leaving} discards it.`);
    if (losses.running) lost.push(`A test run is in progress. ${leaving} stops it.`);
    if (losses.tabs) lost.push('The list of open tabs could not be saved, so they may not open again.');
    return lost.join(' ');
}
