import {createSignal} from "solid-js";
import {Bar, panelId, Tabs} from "../design-system";
import {countRows} from "../lib/rows";
import {holdsBody} from "./outgoing";
import {Table} from "./editing";
import {AuthType} from "./request";
import {AuthPanel} from "./AuthPanel";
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

/** What the Auth tab's dot says; none for No auth. */
function authDot(auth: AuthType) {
    if (auth === AuthType.None) return undefined;
    return auth === AuthType.Inherit ? 'Inherits from parent' : 'Signs in';
}

export function RequestPane() {
    const [section, setSection] = createSignal(Section.Params);

    return (
        <Bar as="section" edge="none" surface="pane" class="flex min-h-0 flex-col" aria-label="Request">
            <Bar edge="bottom" soft surface="surface" class="flex min-h-bar flex-none items-center px-1.5 py-0.5">
                <Tabs
                    name={TABS}
                    label="Request sections"
                    value={section()}
                    onChange={setSection}
                    tabs={[
                        {id: Section.Params, label: 'Params', count: countRows(active().params)},
                        {id: Section.Headers, label: 'Headers', count: countRows(active().headers)},
                        {id: Section.Body, label: 'Body', dot: holdsBody(active()) ? 'Has a body' : undefined},
                        {id: Section.Auth, label: 'Auth', dot: authDot(active().auth)},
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
                <AuthPanel/>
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
