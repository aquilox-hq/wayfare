import {createEffect, createSignal, onSettled, Show} from "solid-js";
import {Bar, Button, type CodeControls, ErrorText, Floating, Icon, IconName, Input, Text} from "../design-system";
import {errorSentence} from "../lib/errors";
import type {Hits} from "../lib/find";
import {type Broken, shownAt} from "../lib/lines";
import {isFindKey} from "../shell/shortcuts";

/** How long typing must pause before a search starts, in ms. */
const PAUSE = 200;

const NO_HITS: Hits = {hits: [], more: false};

/**
 * The search over a response's body, in its top right corner: a field, which
 * match it is at of how many, and the next and previous ones. Every hit is
 * marked in the body by `onFound`, and `show` brings one into view, reading
 * the body up to it if need be. `source` names what is searched; when it
 * changes, the search runs again. `focus` puts the focus back in the field
 * each time it changes, as ⌘F does. Escape is the body's to handle, so that it
 * closes the box from the body's text and from the box's buttons too.
 */
export function BodyFind(props: {
    source: string;
    focus: number;
    search: (query: string) => Promise<Hits>;
    /** The hits to mark, the current one, and the query; [] when there are none. */
    onFound: (hits: Hits, current: number, query: string) => void;
    /** Brings the current hit into view; throws, with the reason, if it cannot. */
    show: (hits: Hits, current: number, query: string) => Promise<void>;
    onClose: () => void;
}) {
    const [query, setQuery] = createSignal('');
    const [found, setFound] = createSignal<Hits>(NO_HITS);
    const [current, setCurrent] = createSignal(-1);
    const [searching, setSearching] = createSignal(false);
    const [error, setError] = createSignal('');
    let field: HTMLInputElement | undefined;
    let timer: number | undefined;
    // the newest search only: an older one may answer after it
    let asked = 0;

    const go = async (index: number) => {
        setCurrent(index);
        props.onFound(found(), index, query());
        if (index < 0) return;
        try {
            setError('');
            await props.show(found(), index, query());
        } catch (e) {
            setError(errorSentence(e));
        }
    };

    createEffect(
        () => [query(), props.source] as const,
        ([text]) => {
            clearTimeout(timer);
            const ask = ++asked;
            setError('');
            if (!text) {
                setFound(NO_HITS);
                setSearching(false);
                void go(-1);
                return;
            }
            setSearching(true);
            timer = setTimeout(async () => {
                try {
                    const hits = await props.search(text);
                    if (ask !== asked) return;
                    setFound(hits);
                    void go(hits.hits.length ? 0 : -1);
                } catch (e) {
                    // a search cancelled by a newer one rejects too: only the newest speaks
                    if (ask === asked) setError(errorSentence(e));
                } finally {
                    if (ask === asked) setSearching(false);
                }
            }, PAUSE);
        },
    );

    createEffect(
        () => props.focus,
        () => {
            field?.focus();
            field?.select();
        },
    );

    onSettled(() => () => {
        clearTimeout(timer);
        props.onFound(NO_HITS, -1, '');
    });

    const step = (by: number) => {
        const n = found().hits.length;
        if (n) void go((current() + by + n) % n);
    };

    const count = () => {
        if (!query()) return '';
        if (searching()) return '…';
        const n = found().hits.length;
        if (!n) return 'No results';
        return `${(current() + 1).toLocaleString()} of ${n.toLocaleString()}${found().more ? '+' : ''}`;
    };

    return (
        <Floating badge class="absolute top-1 right-4 flex w-96 max-w-[calc(100%-2rem)] flex-col gap-1">
            <div class="flex items-center gap-1">
                <Input
                    ref={field}
                    search
                    class="min-w-0 flex-1 pr-2"
                    placeholder="Find in the body"
                    aria-label="Find in the body"
                    value={query()}
                    onInput={(e) => setQuery(e.currentTarget.value)}
                    onKeyDown={(e) => {
                        if (e.isComposing) return;
                        // Escape rises to the body, which closes this box from anywhere in it
                        if (e.key === 'Enter') {
                            e.preventDefault();
                            step(e.shiftKey ? -1 : 1);
                        }
                    }}
                />
                <Text variant="small" tone="faint" class="w-20 flex-none text-center" aria-live="polite">{count()}</Text>
                <Button variant="ghost" size="icon" class="flex-none" aria-label="Previous match" title="Previous match (⇧ Enter)" disabled={!found().hits.length} onClick={() => step(-1)}>
                    <Icon name={IconName.CaretUp} size="sm"/>
                </Button>
                <Button variant="ghost" size="icon" class="flex-none" aria-label="Next match" title="Next match (Enter)" disabled={!found().hits.length} onClick={() => step(1)}>
                    <Icon name={IconName.CaretDown} size="sm"/>
                </Button>
                <Button variant="ghost" size="icon" class="flex-none" aria-label="Close find" title="Close find (Esc)" onClick={() => props.onClose()}>
                    <Icon name={IconName.Close} size="sm"/>
                </Button>
            </div>
            <Show when={error()}>
                <ErrorText class="pb-1">{error()}</ErrorText>
            </Show>
        </Floating>
    );
}

/**
 * Under a JSON body: a JSONPath, whose result the body shows in its place
 * until it is cleared.
 */
export function BodyFilter(props: {
    /** Applies a JSONPath, or with "" clears it; throws, with the reason, if it cannot. */
    filter: (path: string) => Promise<void>;
    filtered: boolean;
    onClose: () => void;
}) {
    const [path, setPath] = createSignal('');
    const [error, setError] = createSignal('');
    let field: HTMLInputElement | undefined;

    onSettled(() => field?.focus());

    const apply = async (value: string) => {
        try {
            setError('');
            await props.filter(value.trim());
        } catch (e) {
            setError(errorSentence(e));
        }
    };
    const clear = () => {
        setPath('');
        void apply('');
    };

    return (
        <Bar edge="top" class="flex-none px-3 py-1.5">
            <div class="flex items-center gap-2">
                <Input
                    ref={field}
                    search
                    class="min-w-0 flex-1 pr-2"
                    placeholder="Filter using JSONPath, such as $.items[*].id, then press Enter"
                    aria-label="Filter using JSONPath"
                    value={path()}
                    onInput={(e) => setPath(e.currentTarget.value)}
                    onKeyDown={(e) => {
                        if (e.isComposing) return;
                        if (e.key === 'Enter') {
                            e.preventDefault();
                            void apply(path());
                        } else if (e.key === 'Escape') {
                            e.preventDefault();
                            if (path() || props.filtered) clear();
                            else props.onClose();
                        }
                    }}
                />
                <Show when={props.filtered}>
                    <Button variant="ghost" size="sm" class="flex-none" onClick={clear}>Clear filter</Button>
                </Show>
                <Button variant="ghost" size="icon" class="flex-none" aria-label="Close filter" title="Close filter" onClick={() => props.onClose()}>
                    <Icon name={IconName.Close} size="sm"/>
                </Button>
            </div>
            <Show when={error()}>
                <ErrorText class="mt-1">{error()}</ErrorText>
            </Show>
        </Bar>
    );
}

/** How many frames a hit waits for the editor to be given the text that holds it. */
const REVEAL_TRIES = 10;

/**
 * Scrolls to text in the editor once it holds it: its text is given to it a
 * frame after it is read. `place` is asked each time, as where the text is
 * drawn may change as the rest of it arrives.
 */
function revealSoon(editor: CodeControls | undefined, place: () => [number, number]) {
    let tries = 0;
    const attempt = () => {
        if (editor?.reveal(...place()) || ++tries > REVEAL_TRIES) return;
        requestAnimationFrame(attempt);
    };
    attempt();
}

/**
 * The find box of one editor: the pane's, or the full-screen view's, each with
 * its own box and its own hits marked. ⌘F opens it from the body, Escape
 * closes it, and the focus goes back to the text.
 */
export type Finder = {
    finding: () => boolean;
    /** Each ⌘F is a new number, which puts the focus back in the box. */
    pressed: () => number;
    open: () => void;
    close: () => void;
    onKey: (e: KeyboardEvent) => void;
    onFound: (hits: Hits, current: number, query: string) => void;
    /** Scrolls to a place in the text as sent, once the editor holds it. */
    reveal: (from: number, to: number) => void;
};

export function createFinder(editor: () => CodeControls | undefined, drawn: () => Broken, canFind: () => boolean): Finder {
    const [finding, setFinding] = createSignal(false);
    const [pressed, setPressed] = createSignal(0);
    const [marked, setMarked] = createSignal<{hits: Hits; current: number; length: number}>({hits: {hits: [], more: false}, current: -1, length: 0});
    // Hits are places in the text as sent; the editor draws it with its longest
    // lines broken, so each is moved past the breaks before it. They are marked
    // again as more of the body is read.
    createEffect(
        () => ({...marked(), breaks: drawn().breaks, shown: drawn().text.length}),
        (m) => editor()?.mark(m.hits.hits.map((h) => ({from: shownAt(m.breaks, h.at), to: shownAt(m.breaks, h.at + m.length)})), m.current),
    );
    const open = () => {
        setFinding(true);
        setPressed((n) => n + 1);
    };
    const close = () => {
        setFinding(false);
        // the box had the focus, or the text did: either way it goes back to the text
        editor()?.focus();
    };
    return {
        finding,
        pressed,
        open,
        close,
        onKey: (e) => {
            if (e.key === 'Escape' && finding()) {
                // the box closes, not the full-screen dialog around it
                e.preventDefault();
                e.stopPropagation();
                close();
            } else if (isFindKey(e) && canFind()) {
                e.preventDefault();
                open();
            }
        },
        onFound: (hits, current, query) => setMarked({hits, current, length: query.length}),
        reveal: (from, to) => revealSoon(editor(), () => [shownAt(drawn().breaks, from), shownAt(drawn().breaks, to)]),
    };
}
