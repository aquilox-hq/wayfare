// What each right-click menu offers. An element picks one with data-menu (and
// data-target); text fields get theirs without asking.
import {EditorView} from "@codemirror/view";
import {Clipboard} from "@wailsio/runtime";
import {currentCollection, library} from "../collections/collections";
import {entryOf} from "../console/console";
import {IconName, openContextMenu, SEPARATOR, toggleContextMenu, type MenuItem, selectedText} from "../design-system";
import {openDialog, openExport, openImport} from "../dialogs/dialogs";
import {deleteEntry, entries} from "../history/history";
import {exchanges, messageText} from "../lib/console";
import {shortcut} from "../lib/platform";
import {Key} from "./shortcuts";
import {readPlace, requestPlace} from "../lib/savedPath";
import {closeRunner, openRunner, runners} from "../runner/runner";
import {askMove, newInFolder} from "../collections/collectionFiles";
import {copyCurl, copyEntryCurl, copySavedCurl, pasteCurl} from "../request/curl";
import {askClose, askCloseOthers, save, saveEntry} from "../request/saving";
import {askRename, duplicate, openEntry, openNew, openSaved, state} from "../request/store";

/** The menus an element can ask for with data-menu. */
export enum Menu {
    Text = 'text',
    Response = 'response',
    Tab = 'tab',
    Request = 'request',
    Folder = 'folder',
    Editor = 'editor',
    History = 'history',
    Runner = 'runner',
    Console = 'console',
}

/** The icons of the menu items, by what they do. */
export const MenuIcon = {
    cut: IconName.Scissors,
    copy: IconName.Copy,
    paste: IconName.Paste,
    selectAll: IconName.SelectAll,
    newTab: IconName.Plus,
    open: IconName.OpenOut,
    save: IconName.Save,
    rename: IconName.Rename,
    move: IconName.Move,
    curl: IconName.Terminal,
    run: IconName.Play,
    duplicate: IconName.Duplicate,
    close: IconName.Close,
    closeOthers: IconName.CloseSquare,
    path: IconName.Path,
    auth: IconName.Lock,
    newFolder: IconName.FolderPlus,
    newCollection: IconName.StackPlus,
    import: IconName.Import,
    export: IconName.Export,
    delete: IconName.Trash,
} as const;

type Field = HTMLInputElement | HTMLTextAreaElement;

/** Cut, copy, paste and select all, for anything that holds editable text. */
function editMenu(of: {
    selected: string;
    empty: boolean;
    secret?: boolean;
    readOnly?: boolean;
    replace: (text: string) => void;
    selectAll: () => void;
}): MenuItem[] {
    const {selected, secret, readOnly, replace} = of;
    return [
        {label: 'Cut', icon: MenuIcon.cut, shortcut: shortcut('X'), disabled: !selected || secret || readOnly, run: () => Clipboard.SetText(selected).then(() => replace(''))},
        {label: 'Copy', icon: MenuIcon.copy, shortcut: shortcut('C'), disabled: !selected || secret, run: () => Clipboard.SetText(selected)},
        {label: 'Paste', icon: MenuIcon.paste, shortcut: shortcut('V'), disabled: readOnly, run: () => Clipboard.Text().then((text) => { if (text) replace(text); })},
        SEPARATOR,
        {label: 'Select All', icon: MenuIcon.selectAll, shortcut: shortcut('A'), disabled: of.empty, run: of.selectAll},
    ];
}

function fieldMenu(field: Field): MenuItem[] {
    // Taken now: the menu takes the focus.
    const start = field.selectionStart ?? 0;
    const end = field.selectionEnd ?? 0;
    return editMenu({
        selected: field.value.slice(start, end),
        empty: !field.value,
        secret: field.type === 'password',
        readOnly: field.readOnly,
        // execCommand keeps the field's undo history and fires its input event.
        replace: (text) => {
            // the menu's Paste raises no paste event for the URL field to see
            if (field.dataset.takesCurl !== undefined && pasteCurl(text)) return;
            field.focus();
            field.setSelectionRange(start, end);
            document.execCommand(text ? 'insertText' : 'delete', false, text);
        },
        selectAll: () => { field.focus(); field.select(); },
    });
}

function editorMenu(element: HTMLElement): MenuItem[] {
    const view = EditorView.findFromDOM(element);
    if (!view) return [];
    const {from, to} = view.state.selection.main;
    return editMenu({
        selected: view.state.sliceDoc(from, to),
        empty: !view.state.doc.length,
        replace: (text) => {
            view.focus();
            view.dispatch(view.state.replaceSelection(text));
        },
        selectAll: () => {
            view.focus();
            view.dispatch({selection: {anchor: 0, head: view.state.doc.length}});
        },
    });
}

const menus: Record<Menu, (element: HTMLElement, target: string) => MenuItem[]> = {
    // Text that can be selected: copy the selection, or else all of it.
    [Menu.Text]: (element) => {
        const text = getSelection()?.toString() || element.textContent || '';
        return [{label: 'Copy', icon: MenuIcon.copy, shortcut: shortcut('C'), run: () => Clipboard.SetText(text)}];
    },
    [Menu.Response]: (element) => {
        // asked of the editor, which also knows what is scrolled out of the page
        const selected = selectedText(element);
        // the whole body is copied from the menu in its bar, which knows what is shown
        return [{label: 'Copy', icon: MenuIcon.copy, shortcut: shortcut('C'), disabled: !selected, run: () => Clipboard.SetText(selected)}];
    },
    [Menu.Tab]: (_, target) => {
        const id = Number(target);
        const request = state.open.find((r) => r.id === id);
        const path = request?.path;
        const place = path === undefined ? undefined : requestPlace(path);
        return [
            {label: 'New Tab', icon: MenuIcon.newTab, shortcut: Key.NewTab, run: () => openNew()},
            SEPARATOR,
            {label: 'Save', icon: MenuIcon.save, shortcut: Key.Save, run: () => save(id)},
            {label: 'Rename…', icon: MenuIcon.rename, shortcut: Key.Rename, run: () => askRename(id)},
            {label: 'Move to…', icon: MenuIcon.move, disabled: !path, run: () => askMove(path!)},
            {label: 'Copy as cURL', icon: MenuIcon.curl, disabled: !request?.url.trim(), run: () => copyCurl(request!)},
            // the tab's folder, or its collection if it is in none
            {label: place?.folder ? 'Run Folder' : 'Run Collection', icon: MenuIcon.run, disabled: !place, run: () => openRunner(place!.collection, place!.folder)},
            SEPARATOR,
            {label: 'Duplicate Tab', icon: MenuIcon.duplicate, run: () => duplicate(id)},
            {label: 'Close Tab', icon: MenuIcon.close, shortcut: Key.Close, run: () => askClose(id)},
            {label: 'Close Other Tabs', icon: MenuIcon.closeOthers, disabled: state.open.length < 2, run: () => askCloseOthers(id)},
        ];
    },
    [Menu.Editor]: editorMenu,
    [Menu.Folder]: (element, path) => {
        // a folder's target is its place: collection/folder
        const {collection, folder: name} = readPlace(path);
        return [
            // a closed folder opens, to show what was added
            {label: 'New Request', icon: MenuIcon.newTab, run: () => newInFolder(path).then(() => { element.closest('details')!.open = true; })},
            {label: 'Run Folder', icon: MenuIcon.run, run: () => openRunner(collection, name)},
            SEPARATOR,
            {label: 'Rename…', icon: MenuIcon.rename, shortcut: Key.Rename, run: () => openDialog({kind: 'renameFolder', path, name})},
            {label: 'Auth…', icon: MenuIcon.auth, run: () => openDialog({kind: 'signIn', path, name})},
            {label: 'Copy Folder Path', icon: MenuIcon.path, run: () => Clipboard.SetText(`${library().dir}/${path}`)},
            SEPARATOR,
            {label: 'Delete…', icon: MenuIcon.delete, danger: true, run: () => openDialog({kind: 'deleteFolder', path, name})},
        ];
    },
    [Menu.Runner]: (_, target) => {
        const runner = runners.open.find((r) => r.id === Number(target));
        if (!runner) return [];
        return [
            {label: 'New Tab', icon: MenuIcon.newTab, shortcut: Key.NewTab, run: () => openNew()},
            SEPARATOR,
            {label: 'Close Tab', icon: MenuIcon.close, shortcut: Key.Close, run: () => closeRunner(runner.id)},
        ];
    },
    [Menu.History]: (_, target) => {
        const entry = entries().find((e) => e.id === Number(target));
        if (!entry) return [];
        return [
            {label: 'Open', icon: MenuIcon.open, run: () => openEntry(entry)},
            {label: 'Save to Collection…', icon: MenuIcon.save, run: () => saveEntry(entry)},
            {label: 'Copy as cURL', icon: MenuIcon.curl, disabled: !entry.request.url.trim(), run: () => copyEntryCurl(entry)},
            SEPARATOR,
            {label: 'Delete', icon: MenuIcon.delete, danger: true, run: () => deleteEntry(entry.id)},
        ];
    },
    [Menu.Console]: (_, target) => {
        const entry = entryOf(Number(target));
        if (!entry) return [];
        // what the opened row shows: the first request, and the last answer, the response, as sent
        const found = exchanges(entry);
        const request = found[0] && messageText(found[0].request);
        const last = found.at(-1)?.response;
        const response = last && messageText(last);
        return [
            {label: 'Copy URL', icon: MenuIcon.copy, run: () => Clipboard.SetText(entry.url)},
            {label: 'Copy Request', icon: MenuIcon.copy, disabled: request === undefined, run: () => Clipboard.SetText(request ?? '')},
            {label: 'Copy Response', icon: MenuIcon.copy, disabled: response === undefined, run: () => Clipboard.SetText(response ?? '')},
        ];
    },
    [Menu.Request]: (_, path) => {
        const saved = library().requests?.find((r) => r.path === path);
        if (!saved) return [];
        return [
            {label: 'Open', icon: MenuIcon.open, run: () => openSaved(saved)},
            {label: 'Rename…', icon: MenuIcon.rename, shortcut: Key.Rename, run: () => openDialog({kind: 'rename', path, name: saved.request.name})},
            {label: 'Move to…', icon: MenuIcon.move, shortcut: Key.Move, run: () => askMove(path)},
            {label: 'Copy File Path', icon: MenuIcon.path, run: () => Clipboard.SetText(`${library().dir}/${path}`)},
            {label: 'Copy as cURL', icon: MenuIcon.curl, disabled: !saved.request.url.trim(), run: () => copySavedCurl(saved)},
            SEPARATOR,
            {label: 'Delete…', icon: MenuIcon.delete, danger: true, run: () => openDialog({kind: 'delete', path, name: saved.request.name})},
        ];
    },
};

/** The menu of the button beside the collection's name, shown under it: first what acts on that collection. */
export function openLibraryMenu(button: HTMLElement) {
    const name = currentCollection();
    toggleContextMenu(button, [
        {heading: 'Collection'},
        {label: 'Rename', icon: MenuIcon.rename, disabled: !name, run: () => openDialog({kind: 'renameCollection', name})},
        {label: 'Run Collection', icon: MenuIcon.run, disabled: !name, run: () => openRunner(name)},
        {label: 'Auth', icon: MenuIcon.auth, disabled: !name, run: () => openDialog({kind: 'signIn', path: name, name})},
        {label: 'Export', icon: MenuIcon.export, disabled: !name, run: () => openExport(name)},
        {label: 'Delete', icon: MenuIcon.delete, danger: true, disabled: !name, run: () => openDialog({kind: 'deleteCollection', name})},
        SEPARATOR,
        {heading: 'Add'},
        {label: 'New Folder', icon: MenuIcon.newFolder, disabled: !name, run: () => openDialog({kind: 'newFolder', collection: name})},
        {label: 'New Collection', icon: MenuIcon.newCollection, run: () => openDialog({kind: 'newCollection'})},
        {label: 'Import', icon: MenuIcon.import, run: openImport},
    ]);
}

/**
 * Open the menu of an element that has data-menu from a button of its own, such
 * as a row's ⋯, under the button.
 */
export function openMenuFrom(button: HTMLElement) {
    const owner = button.closest<HTMLElement>('[data-menu]');
    const items = owner && menus[owner.dataset.menu as Menu]?.(owner, owner.dataset.target ?? '');
    if (!items?.length) return;
    toggleContextMenu(button, items);
}

const textField = 'input:is([type="text"], [type="search"], [type="password"], :not([type])), textarea';

/** Replace the webview's context menu with the app's. */
export function listenForMenus() {
    document.addEventListener('contextmenu', (e) => {
        // While developing, Shift + right-click still reaches Inspect Element.
        if (import.meta.env.DEV && e.shiftKey) return;
        e.preventDefault();

        const target = e.target as Element;
        // A modal draws above everything, so a menu would open behind it.
        if (target.closest('dialog, [role="menu"]')) return;

        const field = target.closest<Field>(textField);
        const owner = target.closest<HTMLElement>('[data-menu]');
        const items = field ? fieldMenu(field) : owner && menus[owner.dataset.menu as Menu]?.(owner, owner.dataset.target ?? '');
        if (!items) return;

        // The keyboard's menu key gives no position: open at the element.
        const at = e.clientX || e.clientY ? {x: e.clientX, y: e.clientY} : {x: target.getBoundingClientRect().left, y: target.getBoundingClientRect().bottom};
        openContextMenu(at.x, at.y, items);
    });
}
