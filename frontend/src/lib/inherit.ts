// Which folder or collection a request inherits from.

/** The nearest of a place, "collection/folder" or "collection", and those around it that `sets` something of its own. */
export function nearestSetting(place: string, sets: (dir: string) => boolean): string | undefined {
    for (let dir = place; dir; dir = dir.slice(0, Math.max(0, dir.lastIndexOf('/')))) {
        if (sets(dir)) return dir;
    }
    return undefined;
}
