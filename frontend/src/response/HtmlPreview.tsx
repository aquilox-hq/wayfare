// A response's HTML drawn as a page. It comes from a server nobody here controls,
// so it gets no scripts, nowhere to go, and nothing from anyone but that server.
import {createEffect, createMemo, createSignal, Show} from "solid-js";
import {Icon, IconName} from "../design-system";

const PATIENCE = 5000; // ms before the page is shown with whatever has arrived

/** Styles, images and fonts may come from the server that answered, and no other. */
const policyFor = (origin: string) =>
    `default-src 'none'; style-src 'unsafe-inline' ${origin}; img-src data: ${origin}; font-src data: ${origin}`;
// A page expects the light colours, whichever theme the app has.
const SCHEME = ':root { color-scheme: light; }';

/** The page without its ways out, and with the policy ahead of everything. */
function sealed(html: string, url: string) {
    // DOMParser runs nothing and loads nothing.
    const page = new DOMParser().parseFromString(html, 'text/html');
    for (const own of page.querySelectorAll('meta[http-equiv], base')) own.remove();
    for (const link of page.querySelectorAll('a, area')) {
        link.removeAttribute('href');
        link.removeAttribute('xlink:href');
    }
    const policy = page.createElement('meta');
    policy.httpEquiv = 'Content-Security-Policy';
    policy.content = policyFor(new URL(url).origin);
    // so that the page's relative addresses lead to its server
    const base = page.createElement('base');
    base.href = url;
    const scheme = page.createElement('style');
    scheme.textContent = SCHEME;
    page.head.prepend(policy, base, scheme);
    return `<!doctype html>${page.documentElement.outerHTML}`;
}

export function HtmlPreview(props: {html: string; url: string}) {
    const page = createMemo(() => sealed(props.html, props.url));
    // The page that has finished loading, so that a new one counts as loading again.
    const [loaded, setLoaded] = createSignal('');

    // A style or image that never answers must not hide the page for good.
    createEffect(page, (next) => {
        const timer = setTimeout(() => setLoaded(next), PATIENCE);
        return () => clearTimeout(timer);
    });

    return (
        <div class="relative size-full">
            {/*
              An empty sandbox allows nothing: no scripts, forms, pop-ups or access to the app.
              The white is behind the frame, not in the page, so a page's own background fills it.
            */}
            <iframe class="block size-full border-0" style={{background: 'white'}} title="Response preview" sandbox="" srcdoc={page()} onLoad={() => setLoaded(page())}/>
            {/* over the frame, which would otherwise show the page before its styles */}
            <Show when={loaded() !== page()}>
                <div class="absolute inset-0 flex items-center justify-center gap-2 bg-well text-faint" role="status">
                    <Icon name={IconName.Spinner} class="animate-spin motion-reduce:animate-none"/>
                    Loading preview…
                </div>
            </Show>
        </div>
    );
}
