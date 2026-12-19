import type {TrackProps, TrackFillProps, TrackSegmentProps} from "./Track.types";
import {tones, heights} from "./Track.styles";

/**
 * A thin rounded bar that holds TrackFills: a phase in the timing chart, a share
 * of tests passed, a step's time against the slowest. `danger` tints the track
 * itself, for a share whose rest failed. Its width goes on `class`.
 */
export function Track(props: TrackProps) {
    return (
        <span class={['relative block rounded-full', heights[props.size ?? 'md'], props.danger ? 'bg-danger-wash' : 'bg-selected', props.class]} aria-hidden="true">
            {props.children}
        </span>
    );
}

/**
 * What fills a Track, from its start or from where `style` places it. Its size
 * and place are worked out at runtime, so they come in `style`.
 */
export function TrackFill(props: TrackFillProps) {
    return <span class={['absolute inset-y-0 min-w-0.5 rounded-full', tones[props.tone], props.class]} style={props.style}/>;
}

/**
 * One step of a run in a bar of steps, in its state's colour: a block of a grid
 * the page lays out, whose row and column come in `style`. `thin` where several
 * rows share the height of one.
 */
export function TrackSegment(props: TrackSegmentProps) {
    return (
        <div
            class={['min-w-0.5 rounded-sm motion-safe:transition-colors', tones[props.tone], props.thin ? 'h-1.5' : 'h-2.5', props.class]}
            style={props.style}
        />
    );
}
