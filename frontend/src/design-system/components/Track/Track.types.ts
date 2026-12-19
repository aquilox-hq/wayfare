import type {JSX} from "@solidjs/web";
import type {heights} from "./Track.styles";

/** The colour of what fills a track: a status, a quiet grey, or a phase of a send's timing. */
export type TrackTone = 'accent' | 'success' | 'warning' | 'danger' | 'neutral' | 'empty' | 'skipped' | 'dns' | 'tcp' | 'tls' | 'waiting' | 'download';

export type TrackProps = {size?: keyof typeof heights; danger?: boolean; class?: JSX.HTMLAttributes<HTMLSpanElement>['class']; children?: JSX.Element};
export type TrackFillProps = {tone: TrackTone; style?: JSX.CSSProperties; class?: JSX.HTMLAttributes<HTMLSpanElement>['class']};
export type TrackSegmentProps = {tone: TrackTone; thin?: boolean; class?: JSX.HTMLAttributes<HTMLDivElement>['class']; style?: JSX.CSSProperties};
