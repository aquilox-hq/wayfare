import type {JSX} from "@solidjs/web";

/** Which side of the bar its hairline is on. */
export type BarEdge = 'top' | 'bottom' | 'left' | 'right' | 'none';
/** The ground of the bar, if not the pane's it sits in. */
export type BarSurface = 'surface' | 'pane' | 'well' | 'well-soft' | 'raised';

export type BarProps = JSX.HTMLAttributes<HTMLElement> & {
    as?: 'div' | 'header' | 'footer' | 'section' | 'nav' | 'aside' | 'li' | 'dl';
    /** The side ruled off from what is next to it. */
    edge: BarEdge;
    /** The hairline at half strength, for a line inside a panel, such as under the console's header. */
    soft?: boolean;
    surface?: BarSurface;
    /** A 2px `danger` line along the bottom, over the hairline, so nothing moves as it comes and goes. */
    alert?: boolean;
};
