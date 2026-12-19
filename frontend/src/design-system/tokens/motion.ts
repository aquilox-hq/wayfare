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
 * Shrink a block from its height to nothing, then call `done` to hide it: what
 * hides it, such as a closing <details>, would otherwise take it away at once.
 * Returns what turns it back while it is still shrinking, growing it again from
 * where it is; undefined when nothing moves, as `done` has already run.
 */
export function collapse(element: Element, done: () => void): (() => void) | undefined {
    if (still()) {
        done();
        return undefined;
    }
    // from where it is now, even part way through growing
    const height = `${element.getBoundingClientRect().height}px`;
    for (const running of element.getAnimations()) running.cancel();
    const animation = element.animate(
        [{height, opacity: 1, overflow: 'hidden'}, {height: '0px', opacity: 0, overflow: 'hidden'}],
        // held at nothing until it is hidden, or it would show whole for a frame before `done`
        {duration: duration(element), easing: 'ease-in', fill: 'forwards'},
    );
    animation.onfinish = () => {
        done();
        animation.cancel();
    };
    return () => {
        // grown back, it lets go, so that the block is free to change height again
        animation.onfinish = () => animation.cancel();
        animation.reverse();
    };
}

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
