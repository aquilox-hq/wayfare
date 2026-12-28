// What closing the app, or some of its tabs, would lose, said before it is lost.

/** What would be lost. */
export type Losses = {
    /** Tabs with unsaved work. */
    unsaved: number;
    /** A test run is going. */
    running: boolean;
    /** What agents do now, as a sentence, or ''. */
    agents: string;
    /** Which tabs are open could not be written to disk. */
    tabs: boolean;
};

const tabs = (count: number, one: string, more: string) => (count === 1 ? `1 tab ${one}` : `${count} tabs ${more}`);

/** The question's text, or '' if nothing would be lost. `leaving` is "Quitting" or "Restarting". */
export function leavingLoses(losses: Losses, leaving: string): string {
    const lost: string[] = [];
    if (losses.unsaved) lost.push(`${tabs(losses.unsaved, 'has', 'have')} unsaved changes. ${leaving} discards them.`);
    if (losses.running) lost.push(`A test run is in progress. ${leaving} stops it.`);
    if (losses.agents) lost.push(`${losses.agents} ${leaving} stops that.`);
    if (losses.tabs) lost.push('The list of open tabs could not be saved, so they may not open again.');
    return lost.join(' ');
}

/** The question's text before `count` tabs are closed. `name` is that of the tab, if there is only one. */
export const closingLoses = (name: string, count: number) => (count > 1
    ? `${count} tabs have unsaved changes. Closing them loses these.`
    : `“${name}” has unsaved changes. Closing it loses them.`);
