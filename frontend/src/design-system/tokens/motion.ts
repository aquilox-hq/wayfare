// Motion is off when the system asks for less of it, or the user turns it off.
// theme/globals.css reads the same attribute, so motion-safe: and motion-reduce: follow both.
const OFF = 'off';

export function setMotion(on: boolean) {
    document.documentElement.dataset.motion = on ? 'on' : OFF;
}

const still = () => document.documentElement.dataset.motion === OFF || matchMedia('(prefers-reduced-motion: reduce)').matches;

/** How long a move takes, in ms: the --motion token, which CSS gives in ms or s. */
function duration(element: Element) {
    const token = getComputedStyle(element).getPropertyValue('--motion').trim();
    return parseFloat(token) * (token.endsWith('ms') ? 1 : 1000);
}

/** Grow a block just shown from nothing to its height. */
export function expand(element: Element) {
    if (still()) return;
    const height = `${element.getBoundingClientRect().height}px`;
    element.animate(
        [{height: '0px', opacity: 0, overflow: 'hidden'}, {height, opacity: 1, overflow: 'hidden'}],
        {duration: duration(element), easing: 'ease-out'},
    );
}

/**
 * Play a move that takes an element away, then call `done` to hide it: what
 * hides it would otherwise take it away at once. The move is held at its end
 * until then, or the element would show whole for a frame before `done`. It is
 * eased out, as an entrance is, so it settles the way an opening does.
 * Returns what turns it back while it is still going, playing it backwards
 * from where it is; undefined when nothing moves, as `done` has already run.
 */
function leave(element: Element, frames: Keyframe[], done: () => void): (() => void) | undefined {
    if (still()) {
        done();
        return undefined;
    }
    for (const running of element.getAnimations()) running.cancel();
    const animation = element.animate(frames, {duration: duration(element), easing: 'ease-out', fill: 'forwards'});
    animation.onfinish = () => {
        done();
        animation.cancel();
    };
    return () => {
        // turned back, it lets go, so that the element is free to change again
        animation.onfinish = () => animation.cancel();
        animation.reverse();
    };
}

/**
 * Shrink a block from its height to nothing, then call `done` to hide it, such
 * as a closing <details>. A click while it shrinks grows it back (see `leave`).
 */
export function collapse(element: Element, done: () => void) {
    // from where it is now, even part way through growing
    const height = `${element.getBoundingClientRect().height}px`;
    return leave(element, [{height, opacity: 1, overflow: 'hidden'}, {height: '0px', opacity: 0, overflow: 'hidden'}], done);
}

/**
 * Fade in an element just shown, such as the console. Only its opacity
 * changes, so nothing around it is laid out again while it does.
 */
export function fadeIn(element: Element) {
    if (still()) return;
    element.animate([{opacity: 0}, {opacity: 1}], {duration: duration(element), easing: 'ease-out'});
}

/** Fade out an element where it is, then call `done` to hide it; it can be turned back (see `leave`). */
export const fadeOut = (element: Element, done: () => void) => leave(element, [{opacity: 1}, {opacity: 0}], done);

/**
 * Slide an element that has just moved in the layout from where it was drawn, `dx` px from
 * its new place, into that place: a dragged tab settling where it was dropped.
 */
export function slideFrom(element: Element, dx: number) {
    if (still() || !dx) return;
    element.animate(
        [{transform: `translateX(${dx}px)`}, {transform: 'translateX(0)'}],
        {duration: duration(element), easing: 'ease-out'},
    );
}
