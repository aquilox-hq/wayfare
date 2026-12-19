import {Window} from "@wailsio/runtime";
import {Button, Dropdown, Icon, IconName, Logo} from "../design-system";
import {activeEnvironment, environments} from "../environments/environments";
import {isMac} from "../lib/platform";
import {Key} from "./shortcuts";
import {changeSettings} from "../settings/settings";
import {CommandPalette} from "./CommandPalette";
import {WindowControls} from "./WindowControls";

const NO_ENVIRONMENT = 'No environment';

export function TopBar(props: {query: string; onQuery: (query: string) => void; onSettings: () => void}) {
    return (
        // This bar is the title bar: it drags the window, except by what says no-drag.
        // On macOS the left padding clears the window buttons (hidden inset title bar);
        // elsewhere the window has no frame, and the bar ends with its own.
        // 36px inside its 1px bottom border, so the 26px fields have 5px above and below.
        // biome-ignore lint/a11y/noStaticElementInteractions: a double click on the title bar zooms the window, as on a native one
        <header
            class={['flex h-[37px] flex-none items-center gap-3 border-b border-border bg-surface whitespace-nowrap [--wails-draggable:drag]', isMac ? 'pr-4 pl-[88px]' : 'pl-4']}
            onDblClick={(e) => {
                // on the bar itself; a Mac does this by its own rules
                if (!isMac && e.target === e.currentTarget) void Window.ToggleMaximise();
            }}
        >
            <Logo/>
            <CommandPalette query={props.query} onQuery={props.onQuery}/>
            {/* by name, which no two share */}
            <Dropdown
                label="Environment"
                size="xs"
                soft
                icon={IconName.Layers}
                class="w-[144px] flex-none [--wails-draggable:no-drag]"
                value={activeEnvironment()?.name ?? NO_ENVIRONMENT}
                options={[NO_ENVIRONMENT, ...environments().map((e) => e.name)].map((value) => ({value}))}
                onChange={(name) => changeSettings({environment: environments().find((e) => e.name === name)?.id ?? ''})}
            />
            <Button variant="ghost" size="icon" class="[--wails-draggable:no-drag]" aria-label="Settings" title={`Settings (${Key.Settings})`} onClick={() => props.onSettings()}>
                <Icon name={IconName.Settings}/>
            </Button>
            {isMac ? null : <WindowControls/>}
        </header>
    );
}
