// Quitting the app, and restarting it into an update: the tabs are kept first, and
// the user is asked if something would still be lost. Go lets the app close by
// itself unless it is held (SessionService.Hold). Imports store.ts and runner.ts,
// which never import this back.
import {Events} from "@wailsio/runtime";
import {createEffect, createRoot} from "solid-js";
import {SessionClosing} from "../../bindings/events";
import {SessionService} from "../../bindings/wayfare/internal/services/session";
import {failed, openDialog} from "../dialogs/dialogs";
import {leavingLoses} from "../lib/leaving";
import {typedSecret} from "../request/follow";
import {keepingFailed, keepNow, unkept} from "../request/keeping";
import {holdsWork, state} from "../request/store";
import {Phase, runners} from "../runner/runner";

const loses = (leaving: string) => leavingLoses({
    unsaved: state.open.filter(holdsWork).length,
    secrets: state.open.filter((request) => typedSecret(request) !== undefined).length,
    running: runners.open.some((runner) => runner.phase === Phase.Running),
    tabs: keepingFailed(),
}, leaving);

export const quit = async () => { await SessionService.Quit(); };

/** Keep the tabs, then leave the app by `leave`, asking first if that would lose something. */
export async function askLeave(kind: 'quit' | 'restart', leave: () => Promise<void>) {
    await keepNow();
    const message = loses(kind === 'quit' ? 'Quitting' : 'Restarting');
    if (message) openDialog({kind, message});
    else await leave();
}

/** Leave the app by `leave`, whatever would be lost: the user has been asked. */
export async function letGo(leave: () => Promise<void>) {
    await SessionService.Hold(false);
    try {
        await leave();
    } catch (error) {
        await SessionService.Hold(true); // it stays open, so the next quit asks again
        throw error;
    }
}

async function answerClosing() {
    // first of all, or Go takes this screen to be stuck and lets the app close
    await SessionService.Heard();
    await askLeave('quit', quit);
}

export function listenForQuit() {
    createRoot(() => createEffect(
        () => unkept() || loses('Quitting') !== '',
        (held) => { void SessionService.Hold(held).catch(failed('Could not keep the app open')); },
    ));
    Events.On(SessionClosing, () => { void answerClosing().catch(failed('Could not quit')); });
}
