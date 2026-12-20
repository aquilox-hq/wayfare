import {createSignal, onSettled, Show} from "solid-js";
import {ContextMenu, Splitter} from "./design-system";
import {searchText} from "./shell/commands";
import {RequestBreadcrumb} from "./request/RequestBreadcrumb";
import {EnvironmentDialog} from "./environments/EnvironmentDialog";
import {RequestDialog} from "./dialogs/RequestDialog";
import {RequestPane} from "./request/RequestPane";
import {RequestTabs} from "./shell/RequestTabs";
import {RunnerView} from "./runner/RunnerView";
import {ResponsePane} from "./response/ResponsePane";
import {ExportDialog} from "./collections/ExportDialog";
import {ImportDialog} from "./collections/ImportDialog";
import {SettingsDialog} from "./settings/SettingsDialog";
import {Sidebar} from "./collections/Sidebar";
import {StatusBar} from "./shell/StatusBar";
import {TopBar} from "./shell/TopBar";
import {UrlBar} from "./request/UrlBar";
import {closeExport, closeImport, exporting, importOpen, closeEnvironments, closeSettings, environmentsOpen, openSettings, settingsDialog} from "./dialogs/dialogs";
import {shownRunner} from "./runner/runner";
import {listenForShortcuts} from "./shell/shortcuts";
import {ConsolePanel} from "./console/ConsolePanel";
import {CONSOLE_HEIGHT, consoleHeight, consoleOpen, resizeConsole} from "./console/console";

const SIDEBAR = 257;
const REQUEST_SHARE = 1 / 2.07; // of the work area; the response gets the rest
const CONSOLE_MIN = 120;
const WORK_MIN = 300; // the height the work area, its tab bar included, keeps above the console
// what else takes the window's height: the top bar (37px) and the status bar (26px)
const BARS = 63;

export function App() {
    const [query, setQuery] = createSignal('');
    // Not saved yet: pane sizes reset when the app restarts.
    const [sidebar, setSidebar] = createSignal(SIDEBAR);
    const [share, setShare] = createSignal(REQUEST_SHARE);
    let panes!: HTMLDivElement;

    onSettled(() => listenForShortcuts());

    return (
        <>
            <TopBar query={query()} onQuery={setQuery} onSettings={() => openSettings()}/>
            <div
                class="grid min-h-0 flex-1"
                // The upper limit keeps the work area usable when the window shrinks.
                style={{'grid-template-columns': `clamp(180px, min(${sidebar()}px, 480px), 100vw - 600px) 0 minmax(0, 1fr)`}}
            >
                <Sidebar query={searchText(query())}/>
                <Splitter label="Resize sidebar" min={180} max={480} reserve={600} onResize={setSidebar} onReset={() => setSidebar(SIDEBAR)}/>
                {/* the work area, and the console under it, which the splitter between them shares out; the sidebar runs beside both */}
                <main class="flex min-h-0 min-w-0 flex-col">
                    <RequestTabs/>
                    <Show
                        when={shownRunner()}
                        fallback={
                            <>
                                <RequestBreadcrumb/>
                                <UrlBar/>
                                <div
                                    ref={panes}
                                    class="grid min-h-0 flex-1"
                                    style={{'grid-template-columns': `minmax(280px, ${share()}fr) 0 minmax(280px, ${1 - share()}fr)`}}
                                >
                                    <RequestPane/>
                                    <Splitter label="Resize request and response" min={280} reserve={280} onResize={(width) => setShare(width / panes.clientWidth)} onReset={() => setShare(REQUEST_SHARE)}/>
                                    <ResponsePane/>
                                </div>
                            </>
                        }
                    >
                        {(runner) => <RunnerView runner={runner()}/>}
                    </Show>
                    <Show when={consoleOpen()}>
                        <Splitter
                            orientation="horizontal"
                            label="Resize the console"
                            min={CONSOLE_MIN}
                            reserve={WORK_MIN}
                            onResize={resizeConsole}
                            onReset={() => resizeConsole(CONSOLE_HEIGHT)}
                        />
                        <div
                            class="flex min-h-0 flex-none flex-col"
                            // The upper limit keeps the work area usable when the window shrinks.
                            style={{height: `clamp(${CONSOLE_MIN}px, ${consoleHeight()}px, 100vh - ${BARS + WORK_MIN}px)`}}
                        >
                            <ConsolePanel/>
                        </div>
                    </Show>
                </main>
            </div>
            <StatusBar/>
            <SettingsDialog open={settingsDialog() !== null} setting={settingsDialog()?.setting} shortcuts={settingsDialog()?.shortcuts} onClose={closeSettings}/>
            <EnvironmentDialog open={environmentsOpen()} onClose={closeEnvironments}/>
            <ImportDialog open={importOpen()} onClose={closeImport}/>
            <ExportDialog collection={exporting()} onClose={closeExport}/>
            <RequestDialog/>
            <ContextMenu/>
        </>
    );
}
