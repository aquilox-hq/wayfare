import {createEffect, createSignal, Show} from "solid-js";
import {Bar, fadeIn, fadeOut, Splitter} from "../design-system";
import {CONSOLE_HEIGHT, consoleHeight, consoleOpen, resizeConsole} from "./console";
import {ConsolePanel} from "./ConsolePanel";

const CONSOLE_MIN = 120;
const WORK_MIN = 300; // the height the work area, its tab bar included, keeps above the console
// what else takes the window's height: the top bar (37px) and the status bar (26px)
const BARS = 63;

/**
 * The console under the work area, with the splitter that sizes it. It is
 * built once and kept while closed, so opening it does not build every row
 * again, and its filter and opened rows stay as they were left. Closed, it is
 * still laid out, but out of the work area's column and unseen (visibility, not
 * display), so opening lays nothing out but the work area, and it takes no
 * clicks and no focus.
 *
 * It fades: in once its room is made, and out where it is before its room goes.
 * Only its opacity changes, so the work area is laid out once each way.
 */
export function ConsoleDrawer() {
    let panel!: HTMLElement;
    // still drawn in its place while it fades out
    const [fading, setFading] = createSignal(false);
    // fades it back in from where it is, if it is opened again while still fading out
    let turnBack: (() => void) | undefined;

    createEffect(
        () => consoleOpen(),
        (open, was) => {
            if (open && turnBack) {
                turnBack();
                turnBack = undefined;
                setFading(false);
            } else if (open) {
                fadeIn(panel);
            } else if (was) {
                setFading(true);
                turnBack = fadeOut(panel, () => {
                    turnBack = undefined;
                    setFading(false);
                });
            }
        },
    );

    const shown = () => consoleOpen() || fading();

    return (
        <>
            <Show when={shown()}>
                <Splitter
                    orientation="horizontal"
                    label="Resize the console"
                    min={CONSOLE_MIN}
                    reserve={WORK_MIN}
                    onResize={resizeConsole}
                    onReset={() => resizeConsole(CONSOLE_HEIGHT)}
                />
            </Show>
            {/* its top edge is its own, under the splitter, so the line fades with the panel;
                its own ground, as the window's (ground) can match its header's (surface) */}
            <Bar
                ref={panel}
                edge="top"
                surface="pane"
                class={['flex min-h-0 flex-none flex-col', shown() ? '' : 'invisible absolute inset-x-0 bottom-0']}
                // The upper limit keeps the work area usable when the window shrinks.
                style={{height: `clamp(${CONSOLE_MIN}px, ${consoleHeight()}px, 100vh - ${BARS + WORK_MIN}px)`}}
            >
                <ConsolePanel/>
            </Bar>
        </>
    );
}
