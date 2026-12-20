// A response's HTML drawn as a page. It comes from a server nobody here controls,
// so it gets no scripts and nowhere to go. Styles, images and fonts come only
// from the server that answered, unless the user asks for the page's images
// from other servers too: loading them tells those servers the page was opened.
import {createEffect, createMemo, createSignal, Show} from "solid-js";
import {Icon, IconName} from "../../icons/Icon";
import {Text} from "../../primitives/Text";
import {Button} from "../Button";
import type {HtmlPreviewProps} from "./HtmlPreview.types";
import {SCHEME} from "./HtmlPreview.styles";

const PATIENCE = 5000; // ms before the page is shown with whatever has arrived

/**
 * Styles, images and fonts may come from the server that answered, and no
 * other; with `images`, pictures from any server over HTTPS too.
 */
const policyFor = (origin: string, images: boolean) =>
    `default-src 'none'; style-src 'unsafe-inline' ${origin}; img-src data: ${origin}${images ? ' https:' : ''}; font-src data: ${origin}`;

/** The addresses a picture in the page is loaded from. */
function pictureAddresses(page: Document): string[] {
    const addresses: string[] = [];
    for (const element of page.querySelectorAll('img[src], input[type="image"][src]')) addresses.push(element.getAttribute('src') ?? '');
    for (const element of page.querySelectorAll('img[srcset], source[srcset]')) {
        // "a.png 1x, b.png 2x": each candidate's address is before its space
        for (const candidate of (element.getAttribute('srcset') ?? '').split(',')) addresses.push(candidate.trim().split(/\s+/)[0]);
    }
    return addresses;
}

/** Whether the page has a picture on a server other than the one that answered. */
function picturesElsewhere(page: Document, url: string): boolean {
    const origin = new URL(url).origin;
    return pictureAddresses(page).some((address) => {
        if (!address || address.startsWith('data:')) return false;
        try {
            const at = new URL(address, url);
            return (at.protocol === 'https:' || at.protocol === 'http:') && at.origin !== origin;
        } catch {
            return false; // not an address at all: nothing would load
        }
    });
}

/**
 * The page without its ways out, and with the policy ahead of everything; and
 * whether it has pictures on other servers, which the policy keeps out unless
 * `images` lets them in.
 */
function sealed(html: string, url: string, images: boolean) {
    // DOMParser runs nothing and loads nothing.
    const page = new DOMParser().parseFromString(html, 'text/html');
    for (const own of page.querySelectorAll('meta[http-equiv], base')) own.remove();
    for (const link of page.querySelectorAll('a, area')) {
        link.removeAttribute('href');
        link.removeAttribute('xlink:href');
    }
    const elsewhere = picturesElsewhere(page, url);
    const policy = page.createElement('meta');
    policy.httpEquiv = 'Content-Security-Policy';
    policy.content = policyFor(new URL(url).origin, images);
    // so that the page's relative addresses lead to its server
    const base = page.createElement('base');
    base.href = url;
    const scheme = page.createElement('style');
    scheme.textContent = SCHEME;
    page.head.prepend(policy, base, scheme);
    return {html: `<!doctype html>${page.documentElement.outerHTML}`, elsewhere};
}

export function HtmlPreview(props: HtmlPreviewProps) {
    // The page whose pictures from other servers the user let in; a new page starts without.
    const [allowed, setAllowed] = createSignal('');
    const images = () => allowed() === props.html;
    const made = createMemo(() => sealed(props.html, props.url, images()));
    const page = () => made().html;
    // The page that has finished loading, so that a new one counts as loading again.
    const [loaded, setLoaded] = createSignal('');

    // A style or image that never answers must not hide the page for good.
    createEffect(page, (next) => {
        const timer = setTimeout(() => setLoaded(next), PATIENCE);
        return () => clearTimeout(timer);
    });

    return (
        <div class="flex size-full flex-col">
            <Show when={made().elsewhere && !images()}>
                <div class="flex flex-none items-center justify-between gap-3 border-b border-border bg-pane px-3 py-1">
                    <Text as="p" variant="small" tone="muted" class="min-w-0 truncate" title="Loading them tells those servers that this page was opened.">
                        Images from other servers are not shown.
                    </Text>
                    <Button variant="link" class="flex-none" onClick={() => setAllowed(props.html)}>
                        <Text variant="small">Show images</Text>
                    </Button>
                </div>
            </Show>
            <div class="relative min-h-0 flex-1">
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
        </div>
    );
}
