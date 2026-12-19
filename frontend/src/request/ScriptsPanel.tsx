import {createMemo, createSignal, Show} from "solid-js";
import {Button, Card, checkJavaScript, type CodeControls, CodeEditor, Icon, IconName, panelId, Separator, Tabs, Text} from "../design-system";
import {Menu} from "../shell/menus";
import {exportScripts, importScripts, setPre, setTests} from "./editing";
import {active} from "./store";
import {ScriptGuide} from "./ScriptGuide";
import {errorSentence} from "../lib/errors";

/** Which of a request's two scripts is on screen. */
enum Script {
    Before = 'before',
    After = 'after',
}

const TABS = 'script';

const labels: Record<Script, string> = {
    [Script.Before]: 'Before request',
    [Script.After]: 'After response',
};

const hints: Record<Script, string> = {
    [Script.Before]: "wa.environment.set('timestamp', Date.now());",
    [Script.After]: "wa.test('status is 200', () => wa.expect(wa.response.status).to.equal(200));",
};


/** A request's scripts: one to run before it is sent, one on the response. */
export function ScriptsPanel() {
    const [script, setScript] = createSignal(Script.After);
    const [guideOpen, setGuideOpen] = createSignal(false);
    // what the last import or export did, or why it did not
    const [transfer, setTransfer] = createSignal<{text: string; failed: boolean}>();
    let editor: CodeControls | undefined;

    const before = () => script() === Script.Before;
    const source = () => (before() ? active().pre : active().tests);
    const problem = createMemo(() => checkJavaScript(source()));
    const line = (at: number) => source().slice(0, at).split('\n').length;

    async function transferScripts(run: () => Promise<string>) {
        try {
            const text = await run();
            setTransfer(text ? {text, failed: false} : undefined);
        } catch (error) {
            setTransfer({text: errorSentence(error), failed: true});
        }
    }

    return (
        <>
            {/* the tabs sit on the editor they switch, without the pane's gap between sections */}
            <div class="flex min-h-0 flex-1 flex-col">
                <Tabs
                    name={TABS}
                    label="Script"
                    value={script()}
                    onChange={setScript}
                    attached
                    tabs={Object.values(Script).map((id) => ({id, label: labels[id]}))}
                />
                {/* one editor serves both tabs, so the panel takes the id of the tab that is selected */}
                <div id={panelId(TABS, script())} role="tabpanel" aria-label={labels[script()]} class="relative min-h-0 flex-1" data-menu={Menu.Editor}>
                    <CodeEditor
                        class="h-full"
                        label={`${labels[script()]} script`}
                        placeholder={hints[script()]}
                        // one key for each script of each request, so that each keeps its own undo history
                        docKey={active().id * 2 + (before() ? 0 : 1)}
                        value={source()}
                        language="javascript"
                        check={checkJavaScript}
                        wrap
                        quietFocus
                        controls={(controls) => { editor = controls; }}
                        onChange={before() ? setPre : setTests}
                    />
                    {/* floats over the corner of the text, clear of the scrollbar */}
                    <Card surface="raised" edge="strong" class="absolute right-4 bottom-2 z-raised flex gap-0.5 p-0.5" role="group" aria-label="Script tools">
                        <Button variant="ghost" size="tool" aria-label="Writing scripts" title="Writing scripts" onClick={() => setGuideOpen(true)}>
                            <Icon name={IconName.Guide}/>
                        </Button>
                        <Button variant="ghost" size="tool" aria-label="Format" title="Format: indent the script" onClick={() => editor?.format()}>
                            <Icon name={IconName.Indent}/>
                        </Button>
                        {/* a hairline that stops short of the edges */}
                        <Separator vertical strong class="my-1"/>
                        <Button variant="ghost" size="tool" aria-label="Import scripts" title="Import the scripts of a request from a Postman collection…" onClick={() => transferScripts(importScripts)}>
                            <Icon name={IconName.Import}/>
                        </Button>
                        <Button variant="ghost" size="tool" aria-label="Export request" title="Export this request, scripts included, as a Postman collection…" onClick={() => transferScripts(exportScripts)}>
                            <Icon name={IconName.Export}/>
                        </Button>
                    </Card>
                </div>
            </div>
            <Show when={problem()}>
                {(found) => (
                    <Text as="p" variant="small" tone="warning" select class="flex-none" role="status">
                        Syntax error. Line {line(found().at)}: {found().message}.
                    </Text>
                )}
            </Show>
            <Show when={transfer()}>
                {(done) => (
                    <Text as="p" variant="small" tone={done().failed ? 'warning' : 'muted'} select class="flex-none" role="status">{done().text}</Text>
                )}
            </Show>
            <ScriptGuide open={guideOpen()} onClose={() => setGuideOpen(false)}/>
        </>
    );
}
