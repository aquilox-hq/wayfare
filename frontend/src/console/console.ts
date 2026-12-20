// The console: each send Go reports (console:entry), single or a run's, the
// newest MAX_ENTRIES. They hold what was really sent, secrets included, so they
// stay in memory and are gone when the app closes. Whether the panel is open,
// and its height, are not saved either, like the sizes of the panes.
import {Events} from "@wailsio/runtime";
import {createSignal} from "solid-js";
import {ConsoleEntry} from "../../bindings/events";
import {appendEntry, type Entry, MAX_ENTRIES} from "../lib/console";

/** The panel's height until it is dragged. */
export const CONSOLE_HEIGHT = 220;
/** The status bar's button that opens the console, which takes the focus when the panel closes. */
export const CONSOLE_BUTTON = 'console-button';

const [entries, setEntries] = createSignal<Entry[]>([]);
const [open, setOpen] = createSignal(false);
const [height, setHeight] = createSignal(CONSOLE_HEIGHT);
let next = 1;

/** The sends held, oldest first. */
export {entries as consoleEntries, open as consoleOpen, height as consoleHeight};

export const toggleConsole = () => setOpen((shown) => !shown);

/** What toggling does now, as the status bar's button and the command palette say it. */
export const consoleToggleLabel = () => (open() ? 'Hide console' : 'Show console');

/** Closes the panel from inside it, and gives the focus to the button that opens it, as the panel's own goes. */
export function closeConsole() {
    setOpen(false);
    document.getElementById(CONSOLE_BUTTON)?.focus();
}

export const resizeConsole = (to: number) => setHeight(to);
export const clearConsole = () => setEntries([]);

/** The send with this number, if it is still held. */
export const entryOf = (id: number) => entries().find((e) => e.id === id);

Events.On(ConsoleEntry, (event) => {
    const entry: Entry = {...event.data, id: next++};
    setEntries((list) => appendEntry(list, entry, MAX_ENTRIES));
});
