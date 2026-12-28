import {createSignal, onSettled} from "solid-js";
import {library} from "../collections/collections";
import {Bar, Breadcrumb} from "../design-system";
import {modifiedText} from "../lib/modified";
import {requestPlace} from "../lib/savedPath";
import {active, destination, nameOf} from "./store";

/** How often "5 min ago" is worked out again. */
const TICK = 30_000;

/** Where the active request is kept, or would be saved: its collection, its folder if any,
 * and its name; then who last modified it. */
export function RequestBreadcrumb() {
    const steps = () => {
        const request = active();
        const place = request.path === undefined ? destination(request) : requestPlace(request.path);
        return [...[place.collection, place.folder].filter(Boolean), nameOf(request)];
    };

    const [now, setNow] = createSignal(Date.now());
    onSettled(() => {
        const timer = setInterval(() => setNow(Date.now()), TICK);
        return () => clearInterval(timer);
    });
    const note = () => {
        const path = active().path;
        const mark = path === undefined ? undefined : library().requests?.find((saved) => saved.path === path)?.modified;
        return mark ? modifiedText(mark, now()) : undefined;
    };

    return (
        <Bar edge="none" surface="pane" class="flex-none px-3 pt-2">
            <Breadcrumb steps={steps()} note={note()} class="flex-1"/>
        </Bar>
    );
}
