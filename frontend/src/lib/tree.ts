import type {Library, Saved} from "../../bindings/wayfare/internal/store/storage";
import {wordsOf} from "./search";

export type Folder = {name: string; path: string; requests: Saved[]};

// every word typed, as the search field finds requests too
function matches(saved: Saved, query: string) {
    const text = `${saved.request.method} ${saved.request.name} ${saved.request.url}`.toLowerCase();
    return wordsOf(query).every((word) => text.includes(word));
}

/**
 * A collection's folders, then the requests in none. A query keeps what matches
 * it; a matching folder keeps everything inside it.
 */
export function toTree(library: Library, collection: string, query: string): {folders: Folder[]; loose: Saved[]} {
    const requests = (library.requests ?? []).filter((r) => r.collection === collection);
    const names = library.collections?.find((c) => c.name === collection)?.folders ?? [];
    const folders = names.flatMap((name): Folder[] => {
        const path = `${collection}/${name}`;
        const inside = requests.filter((r) => r.folder === name);
        if (!query || name.toLowerCase().includes(query)) return [{name, path, requests: inside}];
        const found = inside.filter((r) => matches(r, query));
        return found.length ? [{name, path, requests: found}] : [];
    });
    return {folders, loose: requests.filter((r) => !r.folder && (!query || matches(r, query)))};
}
