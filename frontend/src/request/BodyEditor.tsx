import {createMemo, Match, Show, Switch} from "solid-js";
import {Button, CodeEditor, Dropdown, Segmented, Text} from "../design-system";
import {variableNames} from "../environments/environments";
import {formatJson} from "../lib/json";
import {Menu} from "../shell/menus";
import {bodyContentType} from "./outgoing";
import {CONTENT_TYPE} from "../lib/pretty";
import {setBody, setBodyType, setRawFormat, Table} from "./editing";
import {BodyType, RawFormat} from "./request";
import {active} from "./store";
import {BodyFile} from "./BodyFile";
import {KeyValueTable} from "./KeyValueTable";

const check = (text: string) => (text.trim() ? formatJson(text).problem : undefined);

export function BodyEditor() {
    const type = () => active().bodyType;
    const isJson = () => type() === BodyType.Json;
    const isText = () => isJson() || type() === BodyType.Raw;
    const result = createMemo(() => (isJson() && active().body.trim() ? formatJson(active().body) : undefined));
    const line = (at: number) => active().body.slice(0, at).split('\n').length;
    // A header of the user's own wins, except over form-data, whose boundary the engine sets.
    const contentType = () => {
        const own = type() !== BodyType.Multipart
            && active().headers.find((h) => h.on && h.key.toLowerCase() === CONTENT_TYPE.toLowerCase());
        return own ? own.value : bodyContentType(active());
    };

    return (
        // the body-type buttons sit closer to what they choose than the pane's gap between sections
        <div class="flex min-h-0 flex-1 flex-col gap-2">
            <div class="flex flex-none flex-wrap items-center gap-2">
                <Segmented name="body-type" label="Body type" value={type()} options={Object.values(BodyType)} solid onChange={setBodyType}/>
                <div class="ml-auto flex items-center gap-2">
                    <Show when={type() === BodyType.Raw}>
                        <Dropdown
                            label="Format"
                            size="2xs"
                            value={active().rawFormat}
                            options={Object.values(RawFormat).map((value) => ({value}))}
                            onChange={setRawFormat}
                        />
                    </Show>
                    <Show when={isJson()}>
                        {/* never faded: with nothing it can format it does nothing, and the line below says why */}
                        <Button size="xs" regular onClick={() => { const text = result()?.text; if (text) setBody(text); }}>Format</Button>
                    </Show>
                </div>
            </div>

            <div class="flex min-h-0 flex-1 flex-col gap-2">
                <Switch>
                    <Match when={isText()}>
                        <div class="min-h-0 flex-1" data-menu={Menu.Editor}>
                            <CodeEditor
                                class="h-full"
                                label="Request body"
                                placeholder="Request body"
                                docKey={active().id}
                                value={active().body}
                                language={isJson() ? 'json' : 'text'}
                                check={isJson() ? check : undefined}
                                variables={[...variableNames()]}
                                onChange={setBody}
                            />
                        </div>
                    </Match>
                    <Match when={type() === BodyType.UrlEncoded}>
                        <KeyValueTable table={Table.Form} rows={active().form} noun="Field"/>
                    </Match>
                    <Match when={type() === BodyType.Multipart}>
                        <KeyValueTable table={Table.Multipart} rows={active().multipart} noun="Field" files/>
                    </Match>
                    <Match when={type() === BodyType.Binary}>
                        <BodyFile/>
                    </Match>
                    <Match when={type() === BodyType.None}>
                        <Text as="p" tone="faint">This request is sent without a body.</Text>
                    </Match>
                </Switch>
                <div class="flex flex-none items-start gap-3">
                    <Text as="p" variant="small" tone="warning" select class="min-w-0 flex-1" role="status">
                        <Show when={result()?.problem}>
                            {(problem) => <>Not valid JSON. Line {line(problem().at)}: {problem().message}.</>}
                        </Show>
                    </Text>
                    <Show when={type() !== BodyType.None && contentType()}>
                        <Text as="p" variant="code-sm" tone="faint" class="flex-none">
                            {CONTENT_TYPE}: <code data-menu={Menu.Text}>{contentType()}</code>
                        </Text>
                    </Show>
                </div>
            </div>
        </div>
    );
}
