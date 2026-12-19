import {createSignal, Show} from "solid-js";
import {Dropdown, Field, Input, panelId, Tabs} from "../../design-system";
import {countRows} from "../../lib/rows";
import {holdsBody} from "../../outgoing";
import {setAuth, setToken, Table} from "../../editing";
import {AuthType} from "../../request";
import {active} from "../../store";
import {BodyEditor} from "./BodyEditor";
import {KeyValueTable} from "./KeyValueTable";
import {RequestSettings} from "./RequestSettings";
import {ScriptsPanel} from "./ScriptsPanel";

enum Section {
    Params = 'params',
    Headers = 'headers',
    Body = 'body',
    Auth = 'auth',
    Scripts = 'scripts',
    Settings = 'settings',
}

const TABS = 'request';

const panel = 'flex min-h-0 flex-1 flex-col gap-3 overflow-auto p-3';

export function RequestPane() {
    const [section, setSection] = createSignal(Section.Params);

    return (
        <section class="flex min-h-0 flex-col bg-pane" aria-label="Request">
            <div class="flex min-h-[34px] flex-none items-center border-b border-border px-3 py-0.5">
                <Tabs
                    name={TABS}
                    label="Request sections"
                    value={section()}
                    onChange={setSection}
                    tabs={[
                        {id: Section.Params, label: 'Params', count: countRows(active().params)},
                        {id: Section.Headers, label: 'Headers', count: countRows(active().headers)},
                        {id: Section.Body, label: 'Body', dot: holdsBody(active()) ? 'Has a body' : undefined},
                        {id: Section.Auth, label: 'Auth', dot: active().auth === AuthType.Bearer ? 'Signs in with a token' : undefined},
                        {id: Section.Scripts, label: 'Scripts', dot: active().pre.trim() || active().tests.trim() ? 'Has a script' : undefined},
                        {id: Section.Settings, label: 'Settings'},
                    ]}
                />
            </div>

            <div id={panelId(TABS, Section.Params)} role="tabpanel" class={panel} hidden={section() !== Section.Params}>
                <KeyValueTable table={Table.Params} rows={active().params} noun="Parameter" descriptions/>
            </div>
            <div id={panelId(TABS, Section.Headers)} role="tabpanel" class={panel} hidden={section() !== Section.Headers}>
                <KeyValueTable table={Table.Headers} rows={active().headers} noun="Header"/>
            </div>
            <div id={panelId(TABS, Section.Body)} role="tabpanel" class={panel} hidden={section() !== Section.Body}>
                <BodyEditor/>
            </div>
            <div id={panelId(TABS, Section.Auth)} role="tabpanel" class={panel} hidden={section() !== Section.Auth}>
                <div class="flex flex-col gap-2">
                    <span class="type-small text-muted">Type</span>
                    <Dropdown
                        label="Auth type"
                        value={active().auth}
                        options={Object.values(AuthType).map((value) => ({value}))}
                        onChange={setAuth}
                    />
                </div>
                <Show when={active().auth === AuthType.Bearer}>
                    <Field label="Token">
                        <Input type="password" value={active().token} onInput={(e) => setToken(e.currentTarget.value)}/>
                    </Field>
                </Show>
            </div>
            <div id={panelId(TABS, Section.Scripts)} role="tabpanel" class={panel} hidden={section() !== Section.Scripts}>
                <ScriptsPanel/>
            </div>
            <div id={panelId(TABS, Section.Settings)} role="tabpanel" class={panel} hidden={section() !== Section.Settings}>
                <RequestSettings/>
            </div>
        </section>
    );
}
