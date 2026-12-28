// Who last modified a saved request, in words.
import {type Modified, ModifiedBy} from "../../bindings/wayfare/internal/store/storage";
import {ago, raised} from "./format";

function whoText(mark: Modified) {
    switch (mark.by) {
        case ModifiedBy.ByAgent: return `Last modified by ${mark.agent}`;
        case ModifiedBy.ByOutside: return 'Changed outside Wayfare';
        default: return 'Last modified'; // the user, who needs no name
    }
}

/** What to say of a mark, and when it was, which stands by itself and so starts with a capital. */
export function modifiedText(mark: Modified, now = Date.now()) {
    return {text: whoText(mark), strong: raised(ago(mark.at, now))};
}
