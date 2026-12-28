import {Track, TrackFill} from "../design-system";
import {update} from "./updates";

/** How much of the update is downloaded, as a bar, `wide` as its place. The number is written beside it. */
export function DownloadBar(props: {wide?: boolean}) {
    return (
        <Track class={props.wide ? 'flex-1' : 'w-16 flex-none'}>
            <TrackFill tone="accent" style={{left: '0', width: `${update().percent}%`}}/>
        </Track>
    );
}
