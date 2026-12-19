import {createSignal, Show} from "solid-js";
import {Bar, Dropdown, Field, IconName, panelId, RowAction, Tabs, Text, VariableInput} from "../design-system";
import {variableNames} from "../environments/environments";
import {countRows} from "../lib/rows";
import {holdsBody} from "./outgoing";
import {setAuth, setToken, Table} from "./editing";
import {AuthType} from "./request";
import {active} from "./store";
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
    // the tab whose token is shown, so that another tab's starts hidden
    const [shownFor, setShownFor] = createSignal<number>();
    const tokenShown = () => shownFor() === active().id;

    return (
        <Bar as="section" edge="none" surface="pane" class="flex min-h-0 flex-col" aria-label="Request">
            <Bar edge="bottom" class="flex min-h-bar flex-none items-center px-3 py-0.5">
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
            </Bar>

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
                    <Text variant="small" tone="muted">Type</Text>
                    <Dropdown
                        label="Auth type"
                        value={active().auth}
                        options={Object.values(AuthType).map((value) => ({value}))}
                        onChange={setAuth}
                    />
                </div>
                <Show when={active().auth === AuthType.Bearer}>
                    <Field label="Token">
                        <div class="relative">
                            <VariableInput
                                type={tokenShown() ? 'text' : 'password'}
                                aria-label="Token"
                                spellcheck="false"
                                endRoom
                                // nothing is suggested for text that cannot be seen
                                variables={tokenShown() ? [...variableNames()] : []}
                                value={active().token}
                                onInput={(e) => setToken(e.currentTarget.value)}
                            />
                            <RowAction
                                icon={tokenShown() ? IconName.EyeSlash : IconName.Eye}
                                label={tokenShown() ? 'Hide token' : 'Show token'}
                                reveal="always"
                                class="absolute inset-y-0 right-2 my-auto"
                                onClick={() => setShownFor(tokenShown() ? undefined : active().id)}
                            />
                        </div>
                    </Field>
                </Show>
            </div>
            <div id={panelId(TABS, Section.Scripts)} role="tabpanel" class={panel} hidden={section() !== Section.Scripts}>
                <ScriptsPanel/>
            </div>
            <div id={panelId(TABS, Section.Settings)} role="tabpanel" class={panel} hidden={section() !== Section.Settings}>
                <RequestSettings/>
            </div>
        </Bar>
    );
}
