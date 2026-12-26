import {Show} from "solid-js";

// The mark and the wordmark. The wordmark is Oswald 600 converted to a path, so
// the app needs no extra font.
const WORDMARK = "M7.77 0 1.68 -46.98H9.8L13.05 -18.27L17.17 -46.92H23.61L27.9 -18.33L31.15 -46.98H39.15L33.12 0H25L20.42 -29.75L16.07 0ZM48.05 0 57.16 -46.98H67.77L76.82 0H67.94L66.26 -10.32H58.84L57.04 0ZM59.71 -16.18H65.33L62.49 -35.15ZM93.72 0V-18.62L84.56 -46.98H93.55L98.59 -30.45L103.29 -46.98H111.99L102.94 -18.62V0ZM121.99 0V-46.98H141.83V-40.48H131.56V-27.78H140.26V-21.11H131.56V0ZM150.32 0 159.43 -46.98H170.04L179.09 0H170.22L168.54 -10.32H161.11L159.31 0ZM161.98 -16.18H167.61L164.77 -35.15ZM189.85 0V-46.98H202.03Q206.78 -46.98 210.18 -45.91Q213.57 -44.83 215.4 -42.11Q217.22 -39.38 217.22 -34.57Q217.22 -31.67 216.73 -29.44Q216.24 -27.2 214.99 -25.55Q213.74 -23.9 211.48 -22.91L217.98 0H208.18L202.78 -21.29H199.42V0ZM199.42 -26.97H202.2Q204.52 -26.97 205.86 -27.72Q207.19 -28.48 207.74 -30.02Q208.29 -31.55 208.29 -33.81Q208.29 -37.06 207.1 -38.77Q205.91 -40.48 202.67 -40.48H199.42ZM229.66 0V-46.98H250.14V-40.37H239.23V-27.9H247.64V-21.23H239.23V-6.5H250.25V0Z";

/** The mark alone, its size on `class`. `oneColour` draws the dot in the text colour, not the accent. */
export function LogoMark(props: {class: string; oneColour?: boolean}) {
    return (
        <svg class={props.class} viewBox="11 19 50 34.5" aria-hidden="true">
            <circle class={props.oneColour ? 'fill-current' : 'fill-accent'} cx="36" cy="46" r="7"/>
            <path d="M14,36 A 24 24 0 0 1 58,36" fill="none" stroke="currentColor" stroke-width="5" stroke-linecap="round"/>
        </svg>
    );
}

/** `faded` is the mark alone, large, faint and in one colour, for an empty state; it is decoration, so is not read out. `large` is for the head of a page, as in About. */
export function Logo(props: {faded?: boolean; large?: boolean}) {
    return (
        <span
            class={['inline-flex items-center gap-2', {'opacity-15': props.faded}]}
            role="img"
            aria-label="Wayfare"
            aria-hidden={props.faded ? 'true' : 'false'}
        >
            <LogoMark class={props.faded ? 'h-auto w-20' : props.large ? 'h-4.5 w-6.5' : 'h-3.5 w-5'} oneColour={props.faded}/>
            <Show when={!props.faded}>
                <svg class={[props.large ? 'h-4' : 'h-3', 'w-auto']} viewBox="1.68 -46.98 248.57 46.98" fill="currentColor" aria-hidden="true">
                    <path d={WORDMARK}/>
                </svg>
            </Show>
        </span>
    );
}
