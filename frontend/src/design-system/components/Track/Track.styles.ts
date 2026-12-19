import type {TrackTone} from "./Track.types";

// Full class names, so Tailwind can find them.
export const tones: Record<TrackTone, string> = {
    accent: 'bg-accent',
    success: 'bg-success',
    warning: 'bg-warning',
    danger: 'bg-danger',
    neutral: 'bg-border-strong',
    // a segment not reached yet, the colour of a track's own ground
    empty: 'bg-selected',
    // a segment that will not be reached, such as a step a stop left unsent
    skipped: 'bg-border',
    dns: 'bg-timing-dns',
    tcp: 'bg-timing-tcp',
    tls: 'bg-timing-tls',
    waiting: 'bg-timing-waiting',
    download: 'bg-timing-download',
};
export const heights = {sm: 'h-1', md: 'h-1.5'};
