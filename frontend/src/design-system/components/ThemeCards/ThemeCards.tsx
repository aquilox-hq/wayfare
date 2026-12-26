import {For, Show} from "solid-js";
import {LogoMark} from "../../icons/Logo";
import type {ThemeCardsProps, ThemeChoice} from "./ThemeCards.types";

const choices: ThemeChoice[] = ['System', 'Dark', 'Light'];

// The drawing's saved requests: each one's method colour, and how wide its name is.
const requests = [
    {method: 'bg-method-get', name: 'w-4.5'},
    {method: 'bg-method-post', name: 'w-3.5'},
    {method: 'bg-method-delete', name: 'w-4'},
];

/**
 * A miniature of Wayfare's window in one theme. data-theme gives everything inside
 * that theme's colours, whichever theme the app is in.
 */
function Preview(props: {theme: string; class?: string}) {
    return (
        <span class={['absolute inset-0 flex flex-col bg-pane text-foreground', props.class]} data-theme={props.theme}>
            {/* top bar */}
            <span class="flex h-3.5 flex-none items-center border-b border-border bg-surface px-1.5">
                <LogoMark class="h-2 w-3"/>
            </span>
            <span class="flex min-h-0 flex-1">
                {/* collections */}
                <span class="flex w-10 flex-none flex-col gap-1 border-r border-border bg-surface px-1 pt-1.5">
                    <For each={requests}>
                        {(request) => (
                            <span class="flex h-3 items-center gap-1 px-0.5">
                                <span class={['h-1.5 w-2 rounded-full', request.method]}/>
                                <span class={['h-1.5 rounded-full bg-faint', request.name]}/>
                            </span>
                        )}
                    </For>
                </span>
                <span class="flex min-w-0 flex-1 flex-col">
                    {/* URL field and Send */}
                    <span class="flex h-7 flex-none items-center gap-1 border-b border-border px-1.5">
                        <span class="flex h-4 flex-1 items-center gap-1 rounded-xs border border-border-strong bg-field px-1">
                            <span class="h-1.5 w-3 rounded-full bg-method-get"/>
                        </span>
                        <span class="h-3 w-4.5 rounded-xs bg-accent"/>
                    </span>
                    <span class="flex min-h-0 flex-1">
                        {/* the request */}
                        <span class="flex flex-1 flex-col gap-1.5 border-r border-border px-1.5 pt-2">
                            <span class="h-1.5 w-8 rounded-full bg-muted"/>
                        </span>
                        {/* the response: its status, then its body */}
                        <span class="flex flex-1 flex-col gap-1.5 bg-well px-1.5 pt-2">
                            <span class="h-2 w-5 rounded-full bg-success"/>
                            <span class="h-1.5 w-9 rounded-full bg-info"/>
                        </span>
                    </span>
                </span>
            </span>
        </span>
    );
}

/** One miniature on its own, 150×95px, such as on the page of a theme. `palette` is a `data-theme`. */
export function ThemePreview(props: {palette: string}) {
    return (
        <span class="relative block h-23.75 w-37.5 flex-none overflow-hidden rounded-md border border-border" aria-hidden="true">
            <Preview theme={props.palette}/>
        </span>
    );
}

/**
 * Picks the theme from a preview of each. Native radio buttons, so the arrow keys
 * move between them. What `below` gives takes the place of the card's name, outside
 * its label, so clicking it does not pick the card; the name is still read out.
 */
export function ThemeCards(props: ThemeCardsProps) {
    return (
        <div class="flex gap-3" role="radiogroup" aria-label={props.label}>
            <For each={choices}>
                {(choice) => {
                    const below = props.below?.(choice);
                    return (
                        <div class="flex flex-col items-center gap-2.5">
                            <label class="group flex cursor-pointer flex-col items-center gap-2.5">
                                <input
                                    type="radio"
                                    class="peer sr-only"
                                    name={props.name}
                                    value={choice}
                                    checked={props.value === choice}
                                    onChange={() => props.onChange(choice)}
                                />
                                {/* the chosen card is outlined; a wash around that shows keyboard focus */}
                                <span class="h-23.75 w-37.5 rounded-md outline-offset-2 peer-checked:outline-2 peer-checked:outline-accent peer-focus-visible:ring-7 peer-focus-visible:ring-accent-wash" aria-hidden="true">
                                    <span class="relative block size-full overflow-hidden rounded-md border border-border">
                                        <Preview theme={choice === 'Light' ? props.lightPalette : props.darkPalette}/>
                                        {/* System: the light theme over the right half of the dark one */}
                                        <Show when={choice === 'System'}>
                                            <Preview theme={props.lightPalette} class="[clip-path:inset(0_0_0_50%)]"/>
                                        </Show>
                                    </span>
                                </span>
                                <span class={['type-body text-muted group-hover:text-foreground peer-checked:type-body-strong peer-checked:text-foreground', {'sr-only': below !== undefined}]}>{choice}</span>
                            </label>
                            {below}
                        </div>
                    );
                }}
            </For>
        </div>
    );
}
