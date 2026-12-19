// The whole bodies of the open tabs' responses, which Go keeps in files while
// they are on screen (performance plan, D1).
import {createEffect, createRoot} from "solid-js";
import {BodyService} from "../../bindings/wayfare/internal/services/bodies";
import type {Response as HttpResponse} from "../../bindings/wayfare/internal/core/engine";
import {state} from "../request/store";

/** Where the app serves a body that is drawn as it is (bodies.Route in Go). */
const ROUTE = '/bodies/';

/** The address of a response's whole body, if it is kept. */
export const bodySource = (response: HttpResponse) => (response.bodyId ? `${ROUTE}${response.bodyId}` : undefined);

// A body is let go of as soon as no tab shows it: its response was replaced,
// or its tab closed. One watch over every tab catches each way that happens.
createRoot(() => createEffect(
    () => new Set(state.open.flatMap((request) => (request.response?.bodyId ? [request.response.bodyId] : []))),
    (held, before) => {
        for (const id of before ?? []) {
            if (!held.has(id)) void BodyService.Release(id);
        }
    },
));
