// Which dialog is open: a question about a request, or Settings.
import {createSignal} from "solid-js";
import {errorSentence} from "../lib/errors";

export type RequestQuestion =
    /** Name a tab that has never been saved, and maybe close it afterwards. */
    | {kind: 'save'; id: number; name: string; thenClose?: boolean}
    /** Rename a saved request, by its path, or a tab that has none. */
    | {kind: 'rename'; id?: number; path?: string; name: string}
    | {kind: 'delete'; path: string; name: string}
    | {kind: 'move'; path: string; name: string; collection: string; folder: string}
    | {kind: 'newCollection'}
    | {kind: 'renameCollection'; name: string}
    | {kind: 'deleteCollection'; name: string}
    | {kind: 'clearHistory'; collection: string}
    | {kind: 'clearRuns'; collection: string}
    /** Nothing to decide: what an export or an import did. */
    | {kind: 'notice'; title: string; message: string; notes: string[]}
    | {kind: 'newFolder'; collection: string}
    /** Restart into an update, though something would be lost, as `message` says. */
    | {kind: 'restart'; message: string}
    /** Quit, though something would be lost, as `message` says. */
    | {kind: 'quit'; message: string}
    /** How a collection or a folder signs in, by its path. */
    | {kind: 'signIn'; path: string; name: string}
    /** A folder, by its path (collection/folder) and its name. */
    | {kind: 'renameFolder'; path: string; name: string}
    | {kind: 'deleteFolder'; path: string; name: string}
    /**
     * Close tabs that would lose unsaved work or a typed secret; `keep` is the tab that Close Other Tabs
     * leaves, and `switchTo` the collection being switched to, which closes all.
     */
    | {kind: 'close'; ids: number[]; name: string; keep?: number; switchTo?: string};

/** One kind of question, narrowed: Question<'move'>. */
export type Question<K extends RequestQuestion['kind']> = Extract<RequestQuestion, {kind: K}>;

const [dialog, setDialog] = createSignal<RequestQuestion | null>(null);
export {dialog};

export const openDialog = (next: RequestQuestion) => setDialog(next);
export const closeDialog = () => setDialog(null);

/** Say what went wrong where there is no form to say it in: a notice titled `title`, with Go's message. */
export const failed = (title: string) => (error: unknown) =>
    openDialog({kind: 'notice', title, message: errorSentence(error), notes: []});

/** A setting that Settings can be opened at; also the id of its row there. */
export enum SettingId {
    Theme = 'setting-theme',
    Animations = 'setting-animations',
    ShowTiming = 'setting-show-timing',
    FollowRedirects = 'setting-follow-redirects',
    ReuseConnections = 'setting-reuse-connections',
    Retries = 'setting-retries',
    Cookies = 'setting-cookies',
    Timeout = 'setting-timeout',
    VerifyTls = 'setting-verify-tls',
    Extensions = 'setting-extensions',
    Updates = 'setting-updates',
}

// null while Settings is closed
const [settingsDialog, setSettingsDialog] = createSignal<{setting?: SettingId; shortcuts?: boolean} | null>(null);
export {settingsDialog};

/** Opens Settings, pointing at one setting if given. */
export const openSettings = (setting?: SettingId) => setSettingsDialog({setting});
/** Opens Settings at its list of shortcuts. */
export const openShortcuts = () => setSettingsDialog({shortcuts: true});
export const closeSettings = () => setSettingsDialog(null);

/** Whose release notes What's new shows: those of the version in use, or of the one it can be updated to. */
export enum NotesOf {
    Current = 'current',
    Update = 'update',
}

// null while What's new is closed
const [notesDialog, setNotesDialog] = createSignal<NotesOf | null>(null);
export {notesDialog};

export const openNotes = (of: NotesOf) => setNotesDialog(of);
export const closeNotes = () => setNotesDialog(null);

const [mcpOpen, setMcpOpen] = createSignal(false);
export {mcpOpen};

export const openMcp = () => setMcpOpen(true);
export const closeMcp = () => setMcpOpen(false);

const [importOpen, setImportOpen] = createSignal(false);
export {importOpen};

export const openImport = () => setImportOpen(true);
export const closeImport = () => setImportOpen(false);

// the collection being exported, or '' while the Export dialog is closed
const [exporting, setExporting] = createSignal('');
export {exporting};

export const openExport = (collection: string) => setExporting(collection);
export const closeExport = () => setExporting('');

const [environmentsOpen, setEnvironmentsOpen] = createSignal(false);
export {environmentsOpen};

// the row the dialog opens at, if not the environment in use; the ids are those of `Scripted`
const [environmentsAt, setEnvironmentsAt] = createSignal('');
export {environmentsAt};

export const openEnvironments = () => {
    setEnvironmentsAt('');
    setEnvironmentsOpen(true);
};
/** Opens Environments at one of the variable sets that scripts keep (`Scripted`). */
export const openEnvironmentsAt = (row: string) => {
    setEnvironmentsAt(row);
    setEnvironmentsOpen(true);
};
export const closeEnvironments = () => setEnvironmentsOpen(false);
