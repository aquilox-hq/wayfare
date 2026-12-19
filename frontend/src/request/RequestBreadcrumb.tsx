import {Bar, Breadcrumb} from "../design-system";
import {requestPlace} from "../lib/savedPath";
import {active, destination, nameOf} from "./store";

/** Where the active request is kept, or would be saved: its collection, its folder if any, and its name. */
export function RequestBreadcrumb() {
    const steps = () => {
        const request = active();
        const place = request.path === undefined ? destination(request) : requestPlace(request.path);
        return [...[place.collection, place.folder].filter(Boolean), nameOf(request)];
    };

    return (
        <Bar edge="none" surface="pane" class="flex-none px-3 pt-2">
            <Breadcrumb steps={steps()}/>
        </Bar>
    );
}
