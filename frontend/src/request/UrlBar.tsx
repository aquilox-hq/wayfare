import {Show} from "solid-js";
import {Bar, Button, ErrorText, Hint, Icon, IconName, UrlField} from "../design-system";
import {activeEnvironment, variableNames} from "../environments/environments";
import {Key} from "../shell/shortcuts";
import {urlParts} from "../lib/url";
import {pasteCurl} from "./curl";
import {setMethod, setUrl} from "./editing";
import {loadChanges} from "./reloading";
import {active, cancel, send} from "./store";

export function UrlBar() {
    let bar!: HTMLDivElement;
    const known = (name: string) => variableNames().has(name);
    const unknown = () => urlParts(active().url).filter((part) => part.kind === 'variable' && !known(part.text.slice(2, -2).trim())).map((part) => part.text);

    // a protected environment is named on the button, so that it is read before it is sent to
    const target = () => (activeEnvironment()?.protected ? activeEnvironment()?.name : undefined);
    const sendLabel = () => (target() ? `Send to ${target()}` : 'Send');

    return (
        <Bar ref={bar} edge="bottom" surface="pane" class="flex flex-none flex-wrap gap-2 px-3 pt-2 pb-3">
            <UrlField
                class="flex-1"
                method={active().method}
                onMethod={setMethod}
                known={known}
                variables={[...variableNames()]}
                placeholder="URL or cURL"
                aria-label="URL"
                title={unknown().length ? `No value for ${unknown().join(', ')}` : undefined}
                value={active().url}
                onInput={(e) => setUrl(e.currentTarget.value)}
                data-takes-curl=""
                // read from the clipboard, which still has the line breaks the field would drop
                onPaste={(e) => { if (pasteCurl(e.clipboardData?.getData('text') ?? '')) e.preventDefault(); }}
                // Enter only ever sends; it never cancels.
                onKeyDown={(e) => { if (e.key === 'Enter' && !e.isComposing) send(); }}
            />
            {/* one button, so that it keeps the focus when its job changes */}
            <Button
                variant={active().sending ? 'secondary' : target() ? 'alert' : 'primary'}
                class="min-w-23"
                title={active().sending ? undefined : target() ? `${sendLabel()} (${Key.Send})` : Key.Send}
                aria-keyshortcuts="Meta+Enter Control+Enter"
                onClick={() => (active().sending ? cancel(active().id) : send())}
            >
                {/* both labels share one cell, so the button keeps its width, and its place under the pointer, as it turns to Cancel */}
                <span class="grid items-center justify-items-center">
                    <span class={['col-start-1 row-start-1 flex items-center gap-1', {invisible: active().sending}]}>
                        <Icon name={IconName.Send} size="sm"/>
                        <span class="max-w-48 truncate">{sendLabel()}</span>
                    </span>
                    <span class={['col-start-1 row-start-1', {invisible: !active().sending}]}>Cancel</span>
                </span>
            </Button>
            <Show when={active().fileChanged}>
                <div role="status" class="w-full">
                    <Hint>
                        This file changed on disk. Saving replaces it with what is here.{' '}
                        <Button
                            variant="link"
                            title="Replace what is in this tab with the file"
                            onClick={() => {
                                loadChanges(active().id);
                                // the button goes, so the focus moves to the field above it
                                bar.querySelector('input')?.focus();
                            }}
                        >
                            Load changes
                        </Button>
                    </Hint>
                </div>
            </Show>
            <Show when={active().saveError}>
                <ErrorText class="w-full">{active().saveError}</ErrorText>
            </Show>
        </Bar>
    );
}
