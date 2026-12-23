// Finding commands and requests by what is typed: every word must be somewhere
// in one, and the closest matches come first.

/** What is searched: a name, and other words that find it but are not shown as its name. */
export type Searchable = {label: string; also?: string};

/** The words typed, in lower case. */
export const wordsOf = (query: string) => query.toLowerCase().split(/\s+/).filter(Boolean);

/** How close a match is; a lower number is closer. */
enum Closeness {
    /** The name starts with what was typed. */
    Start,
    /** Each word typed starts a word of the name. */
    WordStarts,
    /** Each word typed is somewhere in the name. */
    Name,
    /** Some word is found only in what else is searched. */
    Also,
}

function closeness({label, also = ''}: Searchable, words: string[]): Closeness | undefined {
    const name = label.toLowerCase();
    const all = `${name} ${also.toLowerCase()}`;
    if (!words.every((word) => all.includes(word))) return undefined;
    if (name.startsWith(words.join(' '))) return Closeness.Start;
    const parts = name.split(/[^\p{L}\p{N}]+/u);
    if (words.every((word) => parts.some((part) => part.startsWith(word)))) return Closeness.WordStarts;
    return words.every((word) => name.includes(word)) ? Closeness.Name : Closeness.Also;
}

/** Those that match, the closest first; equally close ones keep their order. */
function rank<T extends Searchable>(items: T[], words: string[]): {item: T; closeness: Closeness}[] {
    return items
        .flatMap((item) => {
            const found = closeness(item, words);
            return found === undefined ? [] : [{item, closeness: found}];
        })
        .sort((a, b) => a.closeness - b.closeness);
}

/** Those holding every word typed, the closest first. With nothing typed, all of them as they are. */
export const search = <T extends Searchable>(items: T[], query: string): T[] => rank(items, wordsOf(query)).map(({item}) => item);

/**
 * Searches each group, and puts first the group with the closest match, so that
 * the first result is the best one while a group's results stay together. Groups
 * whose best matches are equally close keep their order; empty ones are left out.
 */
export function searchGroups<T extends Searchable>(groups: T[][], query: string): T[][] {
    const words = wordsOf(query);
    return groups
        .map((items) => rank(items, words))
        .filter((found) => found.length)
        .sort((a, b) => a[0].closeness - b[0].closeness)
        .map((found) => found.map(({item}) => item));
}
