// What closing the app, or some of its tabs, would lose, said before it is lost.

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

/** What a tab that is to be closed holds that is in no file. */
export type TabLoss = {unsaved: boolean; secret: boolean};

/** The question's text before tabs are closed. `name` is that of the tab, if there is only one. */
export function closingLoses(name: string, losing: TabLoss[]): string {
    const unsaved = losing.some((tab) => tab.unsaved);
    const secret = losing.some((tab) => tab.secret);
    if (losing.length > 1) {
        const held = [unsaved && 'unsaved changes', secret && 'typed tokens, passwords or keys, which are never saved'].filter(Boolean).join(' or ');
        return `${losing.length} tabs have ${held}. Closing them loses these.`;
    }
    if (!secret) return `“${name}” has unsaved changes. Closing it loses them.`;
    if (!unsaved) return `“${name}” has a typed token, password or key, which is never saved. Closing the tab loses it.`;
    return `“${name}” has unsaved changes, and a typed token, password or key, which is never saved. Closing the tab loses them.`;
}
