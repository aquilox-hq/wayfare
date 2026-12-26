import {Track, TrackFill} from "../design-system";
import {update} from "./updates";

/** How much of the update is downloaded, as a bar. The number is written beside it. */
export function DownloadBar() {
    return (
        <Track class="w-16 flex-none">
            <TrackFill tone="accent" style={{left: '0', width: `${update().percent}%`}}/>
        </Track>
    );
}
