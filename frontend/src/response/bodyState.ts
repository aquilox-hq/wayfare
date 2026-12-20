// The state of one response's body: the view picked, the filter and the text
// shown. The pane and the full-screen view draw the same state (BodyPanel),
// each with an editor and a find box of its own.
import {createEffect, createMemo, createSignal} from "solid-js";
import type {Response as HttpResponse} from "../../bindings/wayfare/internal/core/engine";
import {Form} from "../../bindings/wayfare/internal/services/bodies";
import {findIn, type Hits} from "../lib/find";
import {filterBody, readAll, readOf} from "./bodies";
import {isJson, formOf, prettyHere, rawText, searchNote, shownBody, View, viewsOf} from "./bodyView";

export type BodyState = ReturnType<typeof createBodyState>;

export function createBodyState(response: () => HttpResponse) {
    const [picked, setView] = createSignal(View.Pretty);
    const views = () => viewsOf(response());
    // A choice made for another response may not be on offer for this one.
    const view = () => (views().includes(picked()) ? picked() : views()[0]);
    const read = () => readOf(response());
    // the form of the body the view reads from Go, if it reads one
    const form = () => formOf(view(), response());
    // A body shown in part is read whole, up to its LIMIT, as soon as it is
    // shown: its start is there at once, and the rest follows, which the badge
    // says. After a failure it waits, saying why, for Try again.
    createEffect(
        () => {
            const f = form();
            return f && !read().errors?.[f] ? `${response().bodyId}:${f}` : undefined;
        },
        (key) => {
            const f = form();
            if (key && f) void readAll(response(), f);
        },
    );

    // A JSONPath filter's result, shown in place of the body until it is cleared;
    // it belongs to the response it was made from.
    const [filtered, setFiltered] = createSignal<{bodyId: string; path: string; text: string}>();
    const applied = () => (filtered()?.bodyId === response().bodyId ? filtered() : undefined);
    const [filtering, setFiltering] = createSignal(false);
    const canFilter = () => isJson(response()) && !!response().bodyId;
    /** Opens or closes the filter bar; closed, the body comes back. */
    const openFilter = (open: boolean) => {
        setFiltering(open);
        if (!open) setFiltered(undefined);
    };
    const filter = async (path: string) => {
        const id = response().bodyId;
        if (!path || !id) {
            setFiltered(undefined);
            return;
        }
        const result = await filterBody(response(), path);
        setFiltered({bodyId: id, path, text: result});
    };

    // Pretty of a type indented here; worked out only for Pretty, as it is the slow part
    const here = createMemo(() => (view() === View.Pretty && form() !== Form.FormPretty ? prettyHere(response(), read()) : undefined));
    const shown = createMemo(() => shownBody(view(), response(), read(), applied()?.text, here()));

    return {
        response,
        view,
        views,
        setView,
        form,
        shown,
        /** An HTML page as read so far, for its Preview. */
        html: () => rawText(response(), read()),
        filtered: () => applied() !== undefined,
        filtering,
        canFilter,
        openFilter,
        filter,
        /** Find looks through what the editor is given: the body as far as it is read. */
        search: (query: string): Hits => findIn(shown().text, query),
        /** What the find box says when it searches only part of the body. */
        searchNote: () => searchNote(view(), response(), read(), shown()),
        /**
         * What a search looks through: when it changes, an open search starts
         * again. It changes when another text takes the place of this one (another
         * view, Go's indented copy arriving, another filter), not when more is read.
         */
        searchSource: () => `${response().bodyId}:${view()}:${form() === Form.FormPretty && !!read().pretty}:${applied()?.path}`,
    };
}
