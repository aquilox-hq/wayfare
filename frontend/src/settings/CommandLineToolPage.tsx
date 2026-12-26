import {Browser} from "@wailsio/runtime";
import {createSignal, Match, Show, Switch as Choose} from "solid-js";
import {Button, ErrorText, Icon, IconBadge, IconName, Text} from "../design-system";
import {failedWith} from "../lib/errors";
import {formatSize} from "../lib/format";
import {CLI_GUIDE, RELEASES} from "../lib/links";
import {cancelInstall, deleteFileInPlace, installTool, removeTool, replaceTool, setToolError, tool, toolError, ToolState, ToolWork, toolWork} from "./extensions";
import {Command} from "./Command";
import {PageSection} from "./PageSection";
import {ToolPill} from "./ToolPill";

const CHECK = 'wayfare-cli --version';

/** What the page asks about a file in the tool's place that Wayfare did not install. */
enum Asking {
    Nothing = 'nothing',
    Replace = 'replace',
    Delete = 'delete',
}

/** The page of the command line tool: what it is, how it is, and what can be done with it. */
export function CommandLineToolPage(props: {shown: boolean}) {
    let actions!: HTMLDivElement;
    const [asking, setAsking] = createSignal(Asking.Nothing);

    /**
     * Do something that puts another button in place of the one pressed, and
     * then give the focus to the new one, if it was not moved meanwhile.
     */
    const keepingFocus = async (work: () => Promise<void>) => {
        const refocus = () => requestAnimationFrame(() => {
            if (props.shown && document.activeElement === document.body) actions.querySelector('button')?.focus();
        });
        const done = work();
        refocus();
        await done;
        refocus();
    };

    const install = () => void keepingFocus(installTool);
    const ask = (what: Asking) => void keepingFocus(async () => { setAsking(what); });
    const answer = (work: () => Promise<void>) => {
        setAsking(Asking.Nothing);
        void keepingFocus(work);
    };
    const openGuide = () => void Browser.OpenURL(CLI_GUIDE).catch((error: unknown) => setToolError(failedWith('Could not open the guide.', error)));
    const openReleases = () => void Browser.OpenURL(RELEASES).catch((error: unknown) => setToolError(failedWith('Could not open the Releases page.', error)));
    const is = (...states: ToolState[]) => {
        const now = tool();
        return now !== undefined && states.includes(now.state);
    };
    const idle = () => toolWork() === ToolWork.None;
    const inPlace = () => is(ToolState.Installed, ToolState.Outdated);

    return (
        <div class="flex w-full flex-col gap-4">
            <div class="flex items-center gap-3">
                <IconBadge tone="neutral" size="lg"><Icon name={IconName.Terminal} size="lg"/></IconBadge>
                <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-2">
                        <Text as="h3" variant="subtitle">Command line tool</Text>
                        <span role="status"><ToolPill/></span>
                    </div>
                    <Text as="p" variant="small" tone="muted">Run your saved collections in a terminal or a CI pipeline.</Text>
                </div>
                <div ref={actions} class="flex flex-none gap-2">
                    <Choose>
                        <Match when={toolWork() === ToolWork.Installing}>
                            <Button size="sm" variant="outline" onClick={cancelInstall}>Cancel</Button>
                        </Match>
                        <Match when={idle() && is(ToolState.Absent, ToolState.Unavailable)}>
                            <Show when={is(ToolState.Absent)}>
                                <Button size="sm" variant="primary" onClick={install}>Install</Button>
                            </Show>
                            <Show when={tool()?.leftovers}>
                                <Button size="sm" variant="outline" onClick={() => void keepingFocus(removeTool)}>Clean up</Button>
                            </Show>
                        </Match>
                        <Match when={idle() && is(ToolState.Foreign)}>
                            <Show
                                when={asking() !== Asking.Nothing}
                                fallback={
                                    <>
                                        <Show when={tool()?.backup}>
                                            <Button size="sm" variant="primary" onClick={() => ask(Asking.Replace)}>Replace</Button>
                                        </Show>
                                        <Button size="sm" variant="outline" onClick={() => ask(Asking.Delete)}>Delete file</Button>
                                    </>
                                }
                            >
                                <Button size="sm" onClick={() => ask(Asking.Nothing)}>Cancel</Button>
                                <Show
                                    when={asking() === Asking.Delete}
                                    fallback={<Button size="sm" variant="primary" onClick={() => answer(replaceTool)}>Replace it</Button>}
                                >
                                    <Button size="sm" variant="danger" onClick={() => answer(deleteFileInPlace)}>Delete it</Button>
                                </Show>
                            </Show>
                        </Match>
                        <Match when={is(ToolState.Sandboxed)}>
                            <Button size="sm" variant="outline" onClick={openReleases}>Open Releases page</Button>
                        </Match>
                        <Match when={idle() && inPlace()}>
                            <Show when={is(ToolState.Outdated)}>
                                <Button size="sm" variant="primary" onClick={install}>Update</Button>
                            </Show>
                            <Button size="sm" variant="outline" onClick={() => void keepingFocus(removeTool)}>Uninstall</Button>
                        </Match>
                    </Choose>
                </div>
            </div>
            <Show when={toolError()}>
                <ErrorText>{toolError()}</ErrorText>
            </Show>

            {/* what the pill is too short to say */}
            <Show when={idle()}>
                <Choose>
                    <Match when={is(ToolState.Absent)}>
                        {/* said beside Install, as it changes a file of the user's */}
                        <Text as="p" tone="muted">
                            Downloads {formatSize(tool()!.size)} from GitHub{tool()!.pathFile && `, and adds a line to ${tool()!.pathFile} so that a terminal finds it`}.
                        </Text>
                    </Match>
                    <Match when={is(ToolState.Outdated)}>
                        <Text as="p" tone="muted">Version {tool()!.version} is installed. Update it to {tool()!.latest}, the version of this app.</Text>
                    </Match>
                    <Match when={is(ToolState.Foreign)}>
                        <div class="flex flex-col gap-2">
                            <Text as="p" tone="warning" class="break-words">There is already a file at {tool()!.path} that Wayfare did not install.</Text>
                            <Text as="p" tone="muted" role="status">
                                <Choose fallback="You can keep using it, or delete it. This build of Wayfare has no download to put in its place.">
                                    <Match when={asking() === Asking.Delete}>The file is deleted for good, and nothing is put in its place. Delete it?</Match>
                                    <Match when={asking() === Asking.Replace}>Your file is kept beside it as {tool()!.backup}. Replace it?</Match>
                                    <Match when={tool()!.backup}>
                                        {`Replace keeps your file under another name, downloads ${formatSize(tool()!.size)} from GitHub${tool()!.pathFile && `, and adds a line to ${tool()!.pathFile} so that a terminal finds the tool`}.`}
                                    </Match>
                                </Choose>
                            </Text>
                        </div>
                    </Match>
                    <Match when={is(ToolState.Unavailable)}>
                        <Text as="p" tone="muted">This build of Wayfare has no download for it. A released version has one for most systems.</Text>
                    </Match>
                    <Match when={is(ToolState.Sandboxed)}>
                        <Text as="p" tone="muted">Wayfare runs as a Flatpak here, so it cannot install programs for your terminal. Download wayfare-cli from the Releases page and unpack it.</Text>
                    </Match>
                </Choose>
            </Show>
            <Show when={idle() && tool()?.leftovers}>
                <Text as="p" tone="muted">The tool is gone, but what Wayfare added to your PATH may still be there. Clean up takes it out.</Text>
            </Show>
            <Show when={idle() && tool()?.pathLine}>
                <div class="flex flex-col gap-2">
                    <Text as="p" tone="muted">To use it by its name, run this once in a terminal, then open a new one:</Text>
                    <Command onError={setToolError} line={tool()!.pathLine} copyLabel="Copy the line for the terminal"/>
                </div>
            </Show>

            <PageSection title="Overview">
                <p>wayfare-cli runs a saved collection, or one folder of it, without opening the app.</p>
                <Text as="ul" tone="muted" class="flex list-disc flex-col gap-1 pl-5">
                    <li>Runs your requests with their scripts and tests, in the order the app does.</li>
                    <li>Ends with an error when a test fails, so that a pipeline stops.</li>
                    <li>Writes a JUnit or JSON report.</li>
                    <li>Uses the default settings, not yours, so that every computer gets the same result.</li>
                    <li>Takes secrets as variables, as a token typed in a tab is never saved.</li>
                </Text>
            </PageSection>

            <PageSection title="Usage">
                <Text as="p" tone="muted">Once it is installed, open a new terminal and check that it works:</Text>
                <Command onError={setToolError} line={CHECK} copyLabel="Copy the command"/>
            </PageSection>

            <PageSection title="Information">
                <dl class="grid grid-cols-[80px_1fr] gap-y-2">
                    <Text as="dt" tone="muted">Publisher</Text>
                    <dd>Wayfare</dd>
                    <Show when={tool()?.version || tool()?.latest}>
                        <Text as="dt" tone="muted">Version</Text>
                        <Text as="dd" variant="code" select>{tool()!.version || tool()!.latest}</Text>
                    </Show>
                    <Show when={tool()?.size}>
                        <Text as="dt" tone="muted">Download</Text>
                        <dd>{formatSize(tool()!.size)}, from GitHub</dd>
                    </Show>
                    <Text as="dt" tone="muted">License</Text>
                    <dd>GPL-3.0-or-later</dd>
                    <Show when={tool()?.path}>
                        <Text as="dt" tone="muted">Location</Text>
                        <Text as="dd" variant="code" select class="break-all">{tool()!.path}</Text>
                    </Show>
                    <Show when={inPlace() && tool()!.pathFile}>
                        <Text as="dt" tone="muted">Terminal</Text>
                        <dd>A line in {tool()!.pathFile} lets a terminal find it by its name. Open a new one to use it.</dd>
                    </Show>
                    <Text as="dt" tone="muted">Guide</Text>
                    <dd><Button variant="link" onClick={openGuide}>Read it on GitHub</Button></dd>
                </dl>
            </PageSection>
        </div>
    );
}
