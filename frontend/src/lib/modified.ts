// Who last modified a saved request, in words.
import {type Modified, ModifiedBy} from "../../bindings/wayfare/internal/store/storage";
import {ago} from "./format";

export function modifiedText(mark: Modified, now = Date.now()) {
    const when = ago(mark.at, now);
    switch (mark.by) {
        case ModifiedBy.ByAgent: return `Last modified by ${mark.agent}, ${when}`;
        case ModifiedBy.ByOutside: return `Changed outside Wayfare, ${when}`;
        default: return `Last modified by you, ${when}`;
    }
}
