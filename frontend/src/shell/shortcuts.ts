// Every keyboard shortcut of the app, as Settings lists them. Those that work anywhere in the
// window run from here; the rest belong to a component (a sidebar row, the tab list, the
// command palette) and are only listed. Add each new shortcut here.
import {toggleConsole} from "../console/console";
import {openSettings} from "../dialogs/dialogs";
import {shownModal} from "../design-system";
import {isMac, shortcut} from "../lib/platform";
import {failedPaths} from "../runner/results";
import {closeRunner, Phase, shownRunner, startRun, stopRun} from "../runner/runner";
import {askClose, save} from "../request/saving";
import {active, openNew, send} from "../request/store";

/** Where a shortcut is listed in Settings. */
export enum ShortcutGroup {
    General = 'General',
    Tabs = 'Request tabs',
    Runner = 'Runner',
    Sidebar = 'Sidebar',
}

type Listed = {group: ShortcutGroup; what: string; keys: string[]};

/** A shortcut that works anywhere in the window: a key pressed with ⌘ on a Mac, or Ctrl elsewhere. */
type Bound = Listed & {
    /** KeyboardEvent.key, in lower case. */
    key: string;
    /** Only with the platform's own modifier and no Shift or Alt: a Mac keeps Ctrl with these for editing text. */
    exact?: boolean;
    /** With Alt as well. Alt changes the character a key types on a Mac (⌥C types ç), so `key`, a letter, is matched by its place on the keyboard. */
    alt?: boolean;
    run: (e: KeyboardEvent) => void;
};

// the key held to move a tab or a run's request with the arrows, and in the console's shortcut
const ALT = isMac ? '⌥' : 'Alt';

/**
 * Each shortcut's key as it is shown on this platform. Menus, commands and
 * tooltips show these, so that they say what the list below runs.
 */
export const Key = {
    Send: shortcut('Enter'),
    Save: shortcut('S'),
    Search: shortcut('K'),
    Find: shortcut('F'),
    Settings: shortcut(','),
    NewTab: shortcut('T'),
    Close: shortcut('W'),
    Rename: 'F2',
    Move: 'M',
    Console: shortcut(`${ALT} C`),
} as const;

/** Alt and the left or right arrow, on a tab: which way to move it, -1 or 1. */
export function tabMoveStep(e: KeyboardEvent) {
    if (!e.altKey || e.metaKey || e.ctrlKey) return undefined;
    if (e.key === 'ArrowLeft') return -1;
    if (e.key === 'ArrowRight') return 1;
    return undefined;
}

// a Mac's delete key is Backspace
const DELETE_KEYS = isMac ? ['⌫'] : ['Delete', 'Backspace'];

// The keys of a focused row, such as a saved request in the sidebar. The row
// handles them itself; these say which press is which.

/** F2: rename what has the focus. */
export const isRenameKey = (e: KeyboardEvent) => e.key === Key.Rename;
/** M on its own: move what has the focus. */
export const isMoveKey = (e: KeyboardEvent) => e.key.toUpperCase() === Key.Move && !e.metaKey && !e.ctrlKey && !e.altKey;
/** ⌘F on a Mac, Ctrl+F elsewhere, alone: find in what has the focus, such as a response body. */
/** The platform's own modifier, ⌘ on a Mac or Ctrl elsewhere, without the other one. */
const ownModifierOnly = (e: KeyboardEvent) => (isMac ? e.metaKey && !e.ctrlKey : e.ctrlKey && !e.metaKey);

export const isFindKey = (e: KeyboardEvent) =>
    e.key.toLowerCase() === 'f' && ownModifierOnly(e) && !e.shiftKey && !e.altKey;
/** Delete, or Backspace, which is a Mac's delete key: delete what has the focus. */
export const isDeleteKey = (e: KeyboardEvent) => e.key === 'Delete' || e.key === 'Backspace';

export const SHORTCUTS: (Listed | Bound)[] = [
    {
        group: ShortcutGroup.General, what: 'Send the request', keys: [Key.Send], key: 'enter',
        run: (e) => {
            // a dialog's own Enter goes to the dialog
            if (shownModal()) return;
            // ours alone: the body editor would add a line, and a focused button would be pressed
            e.preventDefault();
            e.stopPropagation();
            if (e.repeat) return;
            // in a runner tab: start a run, or stop the one going on
            const runner = shownRunner();
            if (!runner) send();
            else if (runner.phase === Phase.Running) stopRun(runner.id);
            // on the results, the primary button: the failed ones again, if any
            else if (runner.phase === Phase.Done && failedPaths(runner).length) void startRun(runner.id, failedPaths(runner));
            else void startRun(runner.id);
        },
    },
    {group: ShortcutGroup.General, what: 'Send, from the URL bar', keys: ['Enter']},
    {
        group: ShortcutGroup.General, what: 'Save the request', keys: [Key.Save], key: 's',
        run: (e) => {
            e.preventDefault();
            // not while a dialog is asking something already
            if (!shownModal() && !shownRunner()) void save();
        },
    },
    {group: ShortcutGroup.General, what: 'Search and commands', keys: [Key.Search]},
    {group: ShortcutGroup.General, what: 'Find in the response body, from the body', keys: [Key.Find]},
    {group: ShortcutGroup.General, what: 'Next or previous match in the body', keys: ['Enter', '⇧ Enter']},
    {group: ShortcutGroup.General, what: 'Move through commands and run one', keys: ['↑', '↓', 'Enter']},
    {group: ShortcutGroup.General, what: 'Look in one group of commands', keys: ['/', 'Tab']},
    {
        group: ShortcutGroup.General, what: 'Open settings', keys: [Key.Settings], key: ',',
        run: (e) => {
            e.preventDefault();
            openSettings();
        },
    },
    {
        group: ShortcutGroup.General, what: 'Show or hide the console', keys: [Key.Console], key: 'c', alt: true,
        run: (e) => {
            e.preventDefault();
            if (!e.repeat && !shownModal()) toggleConsole();
        },
    },
    {group: ShortcutGroup.General, what: 'Close a dialog or menu', keys: ['Esc']},

    {
        group: ShortcutGroup.Tabs, what: 'New tab', keys: [Key.NewTab], key: 't', exact: true,
        run: (e) => {
            e.preventDefault();
            if (!e.repeat && !shownModal()) openNew();
        },
    },
    {
        group: ShortcutGroup.Tabs, what: 'Close the current tab', keys: [Key.Close], key: 'w', exact: true,
        run: (e) => {
            e.preventDefault();
            if (e.repeat || shownModal()) return;
            const runner = shownRunner();
            if (runner) closeRunner(runner.id);
            else askClose(active().id);
        },
    },
    {group: ShortcutGroup.Tabs, what: 'Move between tabs', keys: ['←', '→', 'Home', 'End']},
    {group: ShortcutGroup.Tabs, what: 'Rename the request', keys: [Key.Rename]},
    {group: ShortcutGroup.Tabs, what: 'Move the tab left or right', keys: [ALT, '←', '→']},
    {group: ShortcutGroup.Tabs, what: 'Cancel a drag', keys: ['Esc']},

    {group: ShortcutGroup.Runner, what: 'Start the run; stop it while it goes', keys: [Key.Send]},
    {group: ShortcutGroup.Runner, what: 'Run the failed requests again, after a run', keys: [Key.Send]},
    {group: ShortcutGroup.Runner, what: 'Move a request up or down, on its checkbox', keys: [ALT, '↑', '↓']},
    {group: ShortcutGroup.Runner, what: 'Cancel a drag', keys: ['Esc']},
    {group: ShortcutGroup.Runner, what: 'Close the runner tab', keys: [Key.Close]},

    {group: ShortcutGroup.Sidebar, what: 'Rename a request or folder', keys: [Key.Rename]},
    {group: ShortcutGroup.Sidebar, what: 'Move a request', keys: [Key.Move]},
    {group: ShortcutGroup.Sidebar, what: 'Delete a request or folder', keys: DELETE_KEYS},
    {group: ShortcutGroup.Sidebar, what: 'Delete a history entry', keys: DELETE_KEYS},
];

const bound = SHORTCUTS.filter((s): s is Bound => 'run' in s);

/**
 * The platform's modifier and Alt with a letter, found by its place. Ctrl and Alt
 * together are AltGr on many keyboards outside the US, which types letters such
 * as ć: that is typing, not a shortcut.
 */
const withAlt = (e: KeyboardEvent, letter: string) =>
    ownModifierOnly(e) && e.altKey && !e.shiftKey
    && !e.getModifierState('AltGraph') && e.code === `Key${letter.toUpperCase()}`;

function onKey(e: KeyboardEvent) {
    if (!e.metaKey && !e.ctrlKey) return;
    const own = (isMac ? e.metaKey : e.ctrlKey) && !e.shiftKey && !e.altKey;
    const key = e.key.toLowerCase();
    bound.find((s) => (s.alt ? withAlt(e, s.key) : s.key === key && (own || !s.exact)))?.run(e);
}

/** Run the window-wide shortcuts; returns what stops them. */
export function listenForShortcuts() {
    // before whatever has the focus gets the key
    document.addEventListener('keydown', onKey, true);
    return () => document.removeEventListener('keydown', onKey, true);
}
