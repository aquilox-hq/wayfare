// Requests as curl commands: a pasted one opens as a request, and a request is copied as one.
import {Clipboard} from "@wailsio/runtime";
import {RequestService} from "../../bindings/wayfare/internal/services/requests";
import type {Entry} from "../../bindings/wayfare/internal/store/history";
import type {Saved} from "../../bindings/wayfare/internal/store/storage";
import {failed, openDialog} from "../dialogs/dialogs";
import {sendOptions, toSend} from "./outgoing";
import type {OpenRequest} from "./request";
import {fromFile} from "./saved";
import {settings} from "../settings/settings";
import {active, fillOrOpen, fromEntry, placeOf, tabOrFile} from "./store";

// How a curl command starts, perhaps after a shell's prompt.
const CURL_COMMAND = /^\s*(\$ )?curl(\.exe)?\s/;

/**
 * If the text is a curl command, make a request of it and say so. It fills the
 * active tab if nothing is in it, and else a new one.
 */
export function pasteCurl(text: string) {
    if (!CURL_COMMAND.test(text)) return false;
    void importCurl(text);
    return true;
}

async function importCurl(text: string) {
    const id = active().id;
    const place = placeOf(active());
    try {
        const command = await RequestService.ParseCurl(text);
        const {name: _, ...filled} = fromFile(command.request);
        fillOrOpen(id, filled, place);
        if (command.notes?.length) {
            openDialog({kind: 'notice', title: 'cURL command pasted', message: 'The request was filled in, with these differences:', notes: command.notes});
        }
    } catch (error) {
        failed('Could not read the cURL command')(error);
    }
}

/** Put a request on the clipboard as a curl command, what it signs in with included. */
export async function copyCurl(request: OpenRequest) {
    try {
        await Clipboard.SetText(await RequestService.FormatCurl(settings().environment, toSend(request), sendOptions()));
    } catch (error) {
        failed('Copy as cURL failed')(error);
    }
}

/** The same for a saved request, with what its tab holds if it is open. */
export const copySavedCurl = (saved: Saved) => copyCurl(tabOrFile(saved));

/** The same for a history entry. */
export const copyEntryCurl = (entry: Entry) => copyCurl(fromEntry(entry));
