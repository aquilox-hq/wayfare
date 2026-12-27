import {Show} from "solid-js";
import {Hint} from "../design-system";
import {readPlace} from "../lib/savedPath";
import {AuthFields} from "./AuthFields";
import {setSignIn} from "./editing";
import {directoryOf, parentSignIn} from "./inherit";
import {AuthType} from "./request";
import {SecretKeeping} from "./SecretField";
import {active} from "./store";

/** What the active request takes from around it, and from where. */
function inherited() {
    const parent = parentSignIn(directoryOf(active()));
    if (!parent) return 'No auth is set on its folder or collection. Right-click one and choose Auth.';
    const {collection, folder} = readPlace(parent.dir);
    return `${parent.values.auth}, from the ${folder ? `folder ${folder}` : `collection ${collection}`}.`;
}

/** How the active request signs in. */
export function AuthPanel() {
    return (
        <>
            <AuthFields value={active()} types={Object.values(AuthType)} owner={`tab ${active().id}`} keeping={active().secretLocked ? SecretKeeping.Locked : SecretKeeping.Encrypted} onChange={setSignIn}/>
            <Show when={active().auth === AuthType.Inherit}>
                <Hint>{inherited()}</Hint>
            </Show>
        </>
    );
}
