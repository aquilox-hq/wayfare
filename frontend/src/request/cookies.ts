// The stored cookies that go with the active request, as Go's cookie jars hold them.
import {createRoot, createSignal} from "solid-js";
import {RequestService, type StoredCookies} from "../../bindings/wayfare/internal/services/requests";
import {environmentChanges} from "../environments/environments";
import {createLoad} from "../load";
import {settings} from "../settings/settings";
import {active, collectionOf, sendsEnded} from "./store";

// Counts the times the jars were changed from here; the store counts the sends, which may change them too.
const [cookieChanges, setCookieChanges] = createSignal(0);
const cookiesChanged = () => setCookieChanges((n) => n + 1);

const NO_COOKIES: StoredCookies = {site: '', cookies: []};

// A lookup that fails gives no cookies, as it did before this was shared; its
// error is held but not yet shown anywhere.
const cookies = createRoot(() => createLoad({
    // a new object each time, so loading is never read
    key: () => ({on: settings().cookies, collection: collectionOf(active()), environment: settings().environment, url: active().url}),
    ask: (asked) => (asked.on ? RequestService.Cookies(asked.collection, asked.environment, asked.url) : Promise.resolve(NO_COOKIES)),
    empty: NO_COOKIES,
    failure: 'Cookies could not be read.',
    again: () => [cookieChanges(), sendsEnded(), environmentChanges()],
}));

/** The stored cookies that would go with the active request; none while cookies are off. */
export const storedCookies = cookies.value;

/** Forget the stored cookies of one name that go with the active request. */
export async function removeCookie(name: string) {
    const request = active();
    await RequestService.RemoveCookie(collectionOf(request), settings().environment, request.url, name);
    cookiesChanged();
}

/** Forget the cookies for the domain of the active tab's URL. */
export async function clearCookies() {
    const request = active();
    await RequestService.ClearCookies(collectionOf(request), settings().environment, request.url);
    cookiesChanged();
}
