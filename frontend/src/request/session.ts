// Which tabs open again when the app starts: those whose requests are saved, as their
// files hold them. Only the rules are here; keeping.ts carries them out.
import type {Session, Tab} from "../../bindings/wayfare/internal/store/session";
import type {Saved} from "../../bindings/wayfare/internal/store/storage";

/** What the kept tabs open with. */
export type Reopened = {
    open: Saved[];
    /** Which of `open` is shown. */
    active: number;
    /** Those whose files cannot be read just now. */
    unread: Tab[];
};

/**
 * What the kept tabs open with, given the listing of saved requests. One that is not
 * listed was deleted, unless `unreadable` says that its file cannot be read.
 */
export function reopened(session: Session, requests: Saved[], unreadable: (path: string) => boolean): Reopened {
    const result: Reopened = {open: [], active: 0, unread: []};
    (session.tabs ?? []).forEach((tab, index) => {
        const saved = requests.find(({path}) => path === tab.path);
        if (saved) {
            if (index === session.active) result.active = result.open.length;
            result.open.push(saved);
        } else if (unreadable(tab.path)) result.unread.push(tab);
    });
    return result;
}

/** The tabs still waiting for a file that could not be read, less those opened since. */
export const stillWaiting = (unread: Tab[], open: Tab[]) => unread.filter((tab) => !open.some(({path}) => path === tab.path));
