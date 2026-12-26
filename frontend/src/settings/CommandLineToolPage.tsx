import {Browser, Clipboard} from "@wailsio/runtime";
import {Match, Show, Switch as Choose} from "solid-js";
import type {JSX} from "@solidjs/web";
import {Bar, Button, Card, ErrorText, Icon, IconBadge, IconName, Text} from "../design-system";
import {failedWith} from "../lib/errors";
import {formatSize} from "../lib/format";
import {cancelInstall, installTool, removeTool, setToolError, tool, toolError, ToolState, ToolWork, toolWork} from "./extensions";
import {ToolPill} from "./ToolPill";

const GUIDE = 'https://github.com/aquilox-hq/wayfare/blob/main/docs/cli.md';
const RELEASES = 'https://github.com/aquilox-hq/wayfare/releases';
const CHECK = 'wayfare-cli --version';

/** The page of the command line tool: what it is, how it is, and what can be done with it. */
export function CommandLineToolPage(props: {shown: boolean}) {
    let actions!: HTMLDivElement;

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
    const openGuide = () => void Browser.OpenURL(GUIDE).catch((error: unknown) => setToolError(failedWith('Could not open the guide.', error)));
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
                        <Text as="p" tone="warning">There is a file in its place that Wayfare did not install, so it is left alone. To install the tool, move that file away.</Text>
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
                    <Command line={tool()!.pathLine} copyLabel="Copy the line for the terminal"/>
                </div>
            </Show>

            <Section title="Overview">
                <p>wayfare-cli runs a saved collection, or one folder of it, without opening the app.</p>
                <Text as="ul" tone="muted" class="flex list-disc flex-col gap-1 pl-5">
                    <li>Runs your requests with their scripts and tests, in the order the app does.</li>
                    <li>Ends with an error when a test fails, so that a pipeline stops.</li>
                    <li>Writes a JUnit or JSON report.</li>
                    <li>Uses the default settings, not yours, so that every computer gets the same result.</li>
                    <li>Takes secrets as variables, as a token typed in a tab is never saved.</li>
                </Text>
            </Section>

            <Section title="Usage">
                <Text as="p" tone="muted">Once it is installed, open a new terminal and check that it works:</Text>
                <Command line={CHECK} copyLabel="Copy the command"/>
            </Section>

            <Section title="Information">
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
            </Section>
        </div>
    );
}

/** A part of the page, under its heading. */
function Section(props: {title: string; children: JSX.Element}) {
    return (
        <Bar as="section" edge="top" class="flex flex-col gap-2 pt-4">
            <Text as="h4" variant="label" tone="muted">{props.title}</Text>
            {props.children}
        </Bar>
    );
}

/** A command to run in a terminal, with a button that copies it. */
function Command(props: {line: string; copyLabel: string}) {
    const copy = () => void Clipboard.SetText(props.line).catch((error: unknown) => setToolError(failedWith('Could not copy.', error)));
    return (
        <Card surface="field" class="flex w-full items-center gap-3 p-2 pl-3">
            <Text as="code" variant="code-sm" select class="min-w-0 flex-1 break-all">{props.line}</Text>
            <Button size="sm" variant="outline" class="flex-none" aria-label={props.copyLabel} onClick={copy}>Copy</Button>
        </Card>
    );
}
