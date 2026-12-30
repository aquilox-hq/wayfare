import {createEffect, createMemo, createSignal, For, Match, Show, Switch as Choose} from "solid-js";
import {Button, EmptyState, ErrorText, Icon, IconBadge, IconName, ListRowButton, Loading, Pill, SearchField, Segmented, Text} from "../design-system";
import {ExtensionFilter, type ExtensionRow, extensionRows, ExtensionType, MCP_ID, narrowed} from "../lib/extensions";
import {catalogueError, entries, loadCatalogue} from "./catalogue";
import {CommandLineToolPage} from "./CommandLineToolPage";
import {loadTool, setToolError, tool, toolError, ToolState} from "./tool";
import {loadMcp, setMcpError} from "../mcp/mcp";
import {McpPage} from "../mcp/McpPage";
import {McpEnabledPill} from "../mcp/McpPill";
import {loadThemes} from "../settings/settings";
import {setThemeError} from "./themeActions";
import {ThemeFilePage} from "./ThemeFilePage";
import {ThemePage} from "./ThemePage";
import {ThemePill} from "./ThemePill";
import {themes, themesError} from "./themes";
import {ToolPill} from "./ToolPill";

// what is open in place of the list: an extension, by its row's id, or installing from a file
const FILE = 'file';

// what a search looks through, as it finds nothing outside the filter chosen
const searched: Record<ExtensionFilter, string> = {
    [ExtensionFilter.Tools]: 'tool',
    [ExtensionFilter.Themes]: 'theme',
    [ExtensionFilter.Installed]: 'installed extension',
};
const rowId = (type: ExtensionType, id: string) => `extension-${type}-${id}`;

/**
 * Extensions: the list of them, and the page of the one opened. It starts at the list each time it is shown.
 * The filter is the dialog's, as More themes in Appearance opens the list at Themes.
 */
export function ExtensionsPanel(props: {shown: boolean; pointed: boolean; filter: ExtensionFilter; onFilter: (filter: ExtensionFilter) => void}) {
    let back: HTMLButtonElement | undefined;
    let fromFile: HTMLButtonElement | undefined;
    let field: HTMLInputElement | undefined;
    const [opened, setOpened] = createSignal('');
    const [search, setSearch] = createSignal('');

    // looked at each time it is shown, as files can be deleted outside the app
    // an error has been read by the time it is left; one that comes while it is hidden waits to be
    createEffect(() => props.shown, (shown) => {
        if (shown) {
            void loadTool();
            void loadMcp();
            void loadThemes();
            void loadCatalogue();
        } else {
            setToolError('');
            setMcpError('');
            setThemeError('');
            setOpened('');
            setSearch('');
            props.onFilter(ExtensionFilter.Tools);
        }
    });

    const toolInstalled = () => [ToolState.Installed, ToolState.Outdated, ToolState.Foreign].includes(tool()?.state as ToolState);
    const rows = createMemo(() => extensionRows(entries() ?? [], themes(), toolInstalled()));
    const found = createMemo(() => narrowed(rows(), props.filter, search()));
    // the one list where tools and themes stand together, so each row says which it is
    const mixed = () => props.filter === ExtensionFilter.Installed;
    const nothing = () => !found().installed.length && !found().available.length;
    // the app knows its tools and what is installed by itself, so how loading the catalogue went matters only to themes
    const fromCatalogue = () => props.filter === ExtensionFilter.Themes;
    const openedRow = () => [...rows().installed, ...rows().available].find((row) => rowId(row.type, row.id) === opened());

    // the list is back when what was open is gone, as a theme uninstalled that is not in the catalogue
    const onPage = () => opened() === FILE || openedRow() !== undefined;

    // what was pressed is gone, so the focus goes to its counterpart on the other page
    const open = (page: string) => {
        setThemeError('');
        setOpened(page);
        requestAnimationFrame(() => back?.focus());
    };
    const close = () => {
        const page = opened();
        setThemeError('');
        setOpened('');
        void loadCatalogue();
        requestAnimationFrame(() => (document.getElementById(page) ?? fromFile)?.focus());
    };

    return (
        <Show
            when={onPage()}
            fallback={
                <div class="flex flex-col gap-2">
                    <div class="flex items-center justify-between gap-2">
                        <Text as="h2" variant="subtitle">Browse extensions</Text>
                        <Button ref={(el: HTMLButtonElement) => { fromFile = el; }} variant="quietLink" class="flex-none" aria-label="Install from file" title="Install from file" onClick={() => open(FILE)}>
                            <Icon name={IconName.FileUp} size="sm"/>
                            From file
                        </Button>
                    </div>
                    <div class="flex items-center gap-2">
                        <div class="min-w-0 flex-1" data-autofocus={props.pointed ? '' : undefined}>
                            <SearchField ref={(el) => { field = el; }} label="Search extensions" value={search()} onInput={setSearch}/>
                        </div>
                        {/* the list follows the typing, so this only goes to the field */}
                        <Button size="sm" variant="outline" class="flex-none" onClick={() => field?.focus()}>Search</Button>
                    </div>
                    <Segmented name="extension-filter" label="Show" value={props.filter} options={Object.values(ExtensionFilter)} onChange={props.onFilter}/>
                    <Show when={toolError()}><ErrorText>{toolError()}</ErrorText></Show>
                    <Show when={themesError()}><ErrorText>{themesError()}</ErrorText></Show>
                    <Rows title="Installed" rows={found().installed} mixed={mixed()} onOpen={open}/>
                    <Rows title="Available" rows={found().available} mixed={mixed()} onOpen={open}/>
                    <Choose>
                        <Match when={fromCatalogue() && catalogueError()}>
                            <div class="flex items-center gap-3">
                                <ErrorText class="min-w-0 flex-1">{catalogueError()}</ErrorText>
                                <Button size="sm" variant="outline" class="flex-none" onClick={() => void loadCatalogue()}>Try again</Button>
                            </div>
                        </Match>
                        <Match when={fromCatalogue() && !entries()}><Loading>Loading the list of extensions…</Loading></Match>
                        <Match when={nothing() && !search().trim()}><EmptyState>No extensions are installed.</EmptyState></Match>
                        <Match when={nothing()}><EmptyState>No {searched[props.filter]} matches “{search().trim()}”.</EmptyState></Match>
                    </Choose>
                </div>
            }
        >
            <div class="flex flex-col items-start gap-3">
                <Button ref={(el: HTMLButtonElement) => { back = el; }} size="sm" variant="ghost" class="-ml-2" onClick={close}>
                    <Icon name={IconName.CaretLeft} size="xs"/>
                    Extensions
                </Button>
                <Choose>
                    <Match when={opened() === FILE}>
                        <ThemeFilePage onInstalled={(id) => open(rowId(ExtensionType.TypeTheme, id))}/>
                    </Match>
                    <Match when={openedRow()?.id === MCP_ID && openedRow()?.type === ExtensionType.TypeTool}>
                        <McpPage shown={props.shown} icon={openedRow()?.icon ?? ''}/>
                    </Match>
                    <Match when={openedRow()?.type === ExtensionType.TypeTool}>
                        <CommandLineToolPage shown={props.shown} icon={openedRow()?.icon ?? ''}/>
                    </Match>
                    <Match when={openedRow()}>
                        {(row) => <ThemePage row={row()} shown={props.shown} onGone={close}/>}
                    </Match>
                </Choose>
            </div>
        </Show>
    );
}

const isTool = (row: ExtensionRow) => row.type === ExtensionType.TypeTool;
const iconOf = (row: ExtensionRow) => (!isTool(row) ? IconName.Palette : row.id === MCP_ID ? IconName.Plug : IconName.Terminal);

/** How an extension is, in a word or two. */
function RowPill(props: {row: ExtensionRow}) {
    return (
        <Choose fallback={<ThemePill row={props.row}/>}>
            <Match when={isTool(props.row) && props.row.id === MCP_ID}><McpEnabledPill/></Match>
            <Match when={isTool(props.row)}><ToolPill/></Match>
        </Choose>
    );
}

/** A part of the list under its heading, left out when it is empty. */
function Rows(props: {title: string; rows: ExtensionRow[]; mixed: boolean; onOpen: (page: string) => void}) {
    return (
        <Show when={props.rows.length}>
            <section class="flex flex-col gap-1" aria-label={props.title}>
                <Text as="h3" variant="label" tone="muted">{props.title}</Text>
                {/* out by the row's own padding, so that its tile lines up with the text above */}
                <ul class="-mx-3">
                    <For each={props.rows} keyed={(row) => rowId(row.type, row.id)}>
                        {(row) => (
                            <li>
                                <ListRowButton id={rowId(row().type, row().id)} size="item" class="flex items-center gap-3" onClick={() => props.onOpen(rowId(row().type, row().id))}>
                                    <IconBadge tone="neutral" size="md" picture={row().icon}>
                                        <Icon name={iconOf(row())} size="lg"/>
                                    </IconBadge>
                                    <span class="flex min-w-0 flex-1 flex-col">
                                        <span class="flex min-w-0 items-center gap-2">
                                            <Text tone="default" class="truncate">
                                                {row().name}
                                                <Show when={props.mixed}><Text tone="muted">{isTool(row()) ? ' · Tool' : ' · Theme'}</Text></Show>
                                            </Text>
                                            <Show when={row().builtIn}><Pill variant="outline">Built-in</Pill></Show>
                                        </span>
                                        <Text variant="small" tone="muted" class="truncate">{row().about}</Text>
                                    </span>
                                    <RowPill row={row()}/>
                                    <Icon name={IconName.CaretRight} size="xs" class="flex-none"/>
                                </ListRowButton>
                            </li>
                        )}
                    </For>
                </ul>
            </section>
        </Show>
    );
}
