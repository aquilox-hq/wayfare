import {Window} from "@wailsio/runtime";
import {Bar, Button, Dropdown, Icon, IconName, Logo} from "../design-system";
import {openEnvironments} from "../dialogs/dialogs";
import {activeEnvironment, environments, isProtected} from "../environments/environments";
import {isMac} from "../lib/platform";
import {Key} from "./shortcuts";
import {changeSettings, settings} from "../settings/settings";
import {CommandPalette} from "./CommandPalette";
import {WindowControls} from "./WindowControls";

const NO_ENVIRONMENT = 'No environment';

// Either side of the search field. The two are columns of one width, so that the field is in the
// middle of the window, and hold the bar's padding, as it is not the same at both ends.
const SIDE = 'flex h-full items-center gap-3';

export function TopBar(props: {query: string; onQuery: (query: string) => void; onSettings: () => void}) {
    let left!: HTMLDivElement;
    let right!: HTMLDivElement;

    return (
        // This bar is the title bar: it drags the window, except by what says no-drag.
        // On macOS the left side's padding clears the window buttons (hidden inset title bar);
        // elsewhere the window has no frame, and the bar ends with its own.
        // 36px (h-9) and its 1px bottom border, so the 26px fields have 5px above and below.
        <Bar
            as="header"
            edge="bottom"
            surface="surface"
            alert={isProtected(settings().environment)}
            class="box-content grid h-9 flex-none grid-cols-[1fr_auto_1fr] items-center gap-3 whitespace-nowrap [--wails-draggable:drag]"
            onDblClick={(e) => {
                // on the bar's empty parts; a Mac does this by its own rules
                const empty = e.target === e.currentTarget || e.target === left || e.target === right;
                if (!isMac && empty) void Window.ToggleMaximise();
            }}
        >
            <div ref={left} class={[SIDE, isMac ? 'pl-22' : 'pl-4']}><Logo/></div>
            <CommandPalette query={props.query} onQuery={props.onQuery}/>
            <div ref={right} class={[SIDE, 'justify-end', {'pr-4': isMac}]}>
                {/* by name, which no two share */}
                <Dropdown
                    label={isProtected(settings().environment) ? 'Protected environment' : 'Environment'}
                    size="xs"
                    icon={IconName.Layers}
                    class="w-40 flex-none [--wails-draggable:no-drag]"
                    value={activeEnvironment()?.name ?? NO_ENVIRONMENT}
                    options={[...environments().map((e) => ({value: e.name, alert: e.protected ? {icon: IconName.ShieldCheck, label: 'Protected'} : undefined})), {value: NO_ENVIRONMENT, none: true, icon: IconName.Ban}]}
                    onChange={(name) => changeSettings({environment: environments().find((e) => e.name === name)?.id ?? ''})}
                    action={{label: 'Manage', icon: IconName.Settings, run: openEnvironments}}
                />
                <Button variant="ghost" size="icon" class="[--wails-draggable:no-drag]" aria-label="Settings" title={`Settings (${Key.Settings})`} onClick={() => props.onSettings()}>
                    <Icon name={IconName.Settings}/>
                </Button>
                {isMac ? null : <WindowControls/>}
            </div>
        </Bar>
    );
}
