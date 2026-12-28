import {createMemo, createSignal, For, Show} from "solid-js";
import type {Saved} from "../../bindings/wayfare/internal/store/storage";
import {collectionNames, currentCollection, library, libraryError, libraryLoading} from "./collections";
import {Bar, Button, Divided, Dropdown, EmptyState, ErrorText, Icon, IconName, ListRowButton, Loading, type Method, MethodTag, panelId, RowAction, StatusDot, Tabs, Text, textLook} from "../design-system";
import {openDialog, openEnvironments, openMcp} from "../dialogs/dialogs";
import {activeEnvironment} from "../environments/environments";
import {isDeleteKey, isMoveKey, isRenameKey, Key} from "../shell/shortcuts";
import {workingText} from "../lib/mcp";
import {toTree} from "../lib/tree";
import {mcp} from "../mcp/mcp";
import {Menu, openLibraryMenu, openMenuFrom} from "../shell/menus";
import {Phase, runners} from "../runner/runner";
import {askMove, switchCollection} from "./collectionFiles";
import {active, openSaved} from "../request/store";
import {FoldGroup} from "./FoldGroup";
import {HistoryList} from "../history/HistoryList";

const row = 'flex items-center gap-2';
// the full width of the sidebar, with its icon in line with the rows above

// A tool can end its row with a live dot, and says what it stands for
type Tool = {name: string; icon: IconName; open: () => void; live?: () => {label: string; variant: 'success' | 'warning'} | undefined};
const mcpTool: Tool = {name: 'MCP server', icon: IconName.Plug, open: openMcp, live: () => {
    if (!mcp()?.on) return undefined;
    if (mcp()?.problem) return {label: 'It could not start', variant: 'warning'};
    return {label: workingText(mcp()?.active ?? null) || 'On', variant: 'success'};
}};
const environmentsTool: Tool = {name: 'Environments', icon: IconName.Layers, open: openEnvironments, live: () => {
    const used = activeEnvironment();
    return used && {label: `${used.name} is in use`, variant: 'success'};
}};
// the server has a row only while it is enabled, in Extensions; its dialog turns it on
const tools = () => (mcp()?.enabled ? [mcpTool, environmentsTool] : [environmentsTool]);

const SIDEBAR_ID = 'sidebar';

// Focus a row once a dialog has closed: renaming or moving rebuilds it under its new path, which drops the focus.
const focusIn = (selector: string) => requestAnimationFrame(() => {
    document.getElementById(SIDEBAR_ID)?.querySelector<HTMLElement>(selector)?.focus();
});
/** Focus a saved request's row, by its path. */
export const focusRequestRow = (path: string) => focusIn(`[data-target="${CSS.escape(path)}"]`);
/** Focus a folder's row, by its path. */
export const focusFolderRow = (path: string) => focusIn(`summary[data-target="${CSS.escape(path)}"]`);

function SavedRow(props: {saved: Saved; nested?: boolean}) {
    return (
        <ListRowButton
            size="row"
            mark="current"
            class={[row, {'pl-7': props.nested}]}
            data-menu={Menu.Request}
            data-target={props.saved.path}
            aria-current={active().path === props.saved.path ? 'true' : 'false'}
            aria-keyshortcuts="F2 M Delete"
            onClick={() => openSaved(props.saved)}
            onKeyDown={(e) => {
                const question = {path: props.saved.path, name: props.saved.request.name};
                if (isRenameKey(e)) openDialog({kind: 'rename', ...question});
                else if (isMoveKey(e)) askMove(question.path);
                else if (isDeleteKey(e)) openDialog({kind: 'delete', ...question});
                else return;
                e.preventDefault();
            }}
        >
            <MethodTag method={props.saved.request.method as Method} width="sm"/>
            <span class="min-w-0 truncate">{props.saved.request.name}</span>
        </ListRowButton>
    );
}

/** How the run of a folder is going, while its runner tab is open: running, or how many failed. */
function FolderRun(props: {collection: string; folder: string}) {
    const runner = () => runners.open.find((r) => r.collection === props.collection && r.folder === props.folder);
    const failed = () => (runner()?.phase === Phase.Done ? runner()?.summary?.failed ?? 0 : 0);
    return (
        <>
            <Show when={runner()?.phase === Phase.Running}>
                <StatusDot variant="info" label="Running"/>
            </Show>
            <Show when={failed()}>
                <Text variant="code-sm" tone="danger">{failed()} failed</Text>
            </Show>
        </>
    );
}

const TABS = 'sidebar';

/** What the sidebar lists for its collection. */
enum View {
    Collections = 'Collections',
    History = 'History',
}

// books on a shelf, and a clock wound back
const views = [
    {id: View.Collections, label: View.Collections, icon: IconName.Library},
    {id: View.History, label: View.History, icon: IconName.History},
];

export function Sidebar(props: {query: string}) {
    const [view, setView] = createSignal(View.Collections);
    const query = () => props.query.trim().toLowerCase();
    const isEmpty = (tree: ReturnType<typeof toTree>) => !tree.folders.length && !tree.loose.length;
    const tree = createMemo(() => {
        const found = toTree(library(), currentCollection(), query());
        // the search finds commands too, so what matches nothing here is left to it
        return query() && isEmpty(found) ? toTree(library(), currentCollection(), '') : found;
    });

    return (
        <Bar as="aside" id={SIDEBAR_ID} edge="right" surface="surface" class="flex min-h-0 min-w-0 flex-col overflow-hidden">
            <Tabs
                name={TABS}
                label="Sidebar view"
                boxed
                value={view()}
                tabs={views}
                onChange={setView}
            />
            <div id={panelId(TABS, view())} role="tabpanel" aria-label={view()} class="min-h-0 flex-1 overflow-auto px-2 pt-1 pb-3">
                <div class="flex items-center gap-1 pb-2">
                    <Dropdown
                        label="Collection"
                        size="sm"
                        ghost
                        class="min-w-0 flex-1"
                        buttonClass={textLook('strong')}
                        value={currentCollection()}
                        options={collectionNames().map((value) => ({value}))}
                        onChange={switchCollection}
                    />
                    <Button
                        variant="ghost"
                        size="icon"
                        class="flex-none"
                        aria-label="Collection actions"
                        aria-haspopup="menu"
                        title="Collection actions"
                        onClick={(e) => openLibraryMenu(e.currentTarget)}
                    >
                        <Icon name={IconName.Dots} size="md"/>
                    </Button>
                </div>
                <Show when={view() === View.Collections} fallback={<HistoryList query={props.query}/>}>
                    {/* keyed by name and path, so that a new listing keeps folders closed and the focus in place */}
                    <For each={tree().folders} keyed={(folder) => folder.name}>
                        {(folder) => (
                            <FoldGroup
                                data-menu={Menu.Folder}
                                data-target={folder().path}
                                aria-keyshortcuts="F2 Delete"
                                onKeyDown={(e) => {
                                    if (isRenameKey(e)) openDialog({kind: 'renameFolder', path: folder().path, name: folder().name});
                                    else if (isDeleteKey(e)) openDialog({kind: 'deleteFolder', path: folder().path, name: folder().name});
                                    else return;
                                    e.preventDefault();
                                }}
                                label={<>
                                    <Icon name={IconName.Folder} tone="faint" quiet/>
                                    <span class="min-w-0 truncate">{folder().name}</span>
                                    <span class="ml-auto flex flex-none items-center gap-1">
                                        <FolderRun collection={currentCollection()} folder={folder().name}/>
                                        <RowAction
                                            icon={IconName.Dots}
                                            label={`${folder().name} actions`}
                                            title="Folder actions"
                                            aria-haspopup="menu"
                                            onClick={(e) => {
                                                // the summary would fold the folder
                                                e.preventDefault();
                                                e.stopPropagation();
                                                openMenuFrom(e.currentTarget);
                                            }}
                                            onKeyDown={(e) => e.stopPropagation()}
                                        />
                                    </span>
                                </>}
                            >
                                <For each={folder().requests} keyed={(saved) => saved.path}>
                                    {(saved) => <SavedRow saved={saved()} nested/>}
                                </For>
                            </FoldGroup>
                        )}
                    </For>
                    <For each={tree().loose} keyed={(saved) => saved.path}>
                        {(saved) => <SavedRow saved={saved()}/>}
                    </For>
                    <Show when={libraryLoading()}>
                        <Loading class="px-2">Loading saved requests…</Loading>
                    </Show>
                    <Show when={isEmpty(tree()) && !libraryLoading()}>
                        <EmptyState class="px-2">No saved requests yet. Press {Key.Save} to save one.</EmptyState>
                    </Show>
                    <Show when={libraryError()}>
                        <ErrorText class="px-2 pt-2">{libraryError()}</ErrorText>
                    </Show>
                    <For each={library().problems ?? []}>
                        {(problem) => <Text as="p" variant="small" tone="warning" select class="px-2 pt-2 break-words">Could not read {problem}</Text>}
                    </For>
                </Show>
            </div>
            {/* stays in view however long the list above it grows */}
            <Bar as="nav" edge="top" class="flex-none" aria-label="Tools">
                <Divided class={textLook(undefined, 'muted')}>
                    <For each={tools()}>
                        {(tool) => (
                            <ListRowButton size="tool" class={row} onClick={tool.open}>
                                <Icon name={tool.icon} size="sm" quiet/>
                                <span class="min-w-0 flex-1 truncate">{tool.name}</span>
                                <Show when={tool.live?.()}>
                                    {(live) => <StatusDot variant={live().variant} dim={live().variant === 'success'} label={live().label}/>}
                                </Show>
                            </ListRowButton>
                        )}
                    </For>
                </Divided>
            </Bar>
        </Bar>
    );
}
