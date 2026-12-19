import type {Cookie} from "../../bindings/wayfare/internal/core/engine";
import {ReadOnlyTable} from "../design-system";
import {Menu} from "../shell/menus";

const ends = (cookie: Cookie) => {
    if (cookie.removed) return 'Removed';
    return cookie.expires ? `Expires ${new Date(cookie.expires).toLocaleString()}` : 'No expiry date';
};

const note = (cookie: Cookie) =>
    [cookie.domain, cookie.path, ends(cookie), cookie.secure && 'Secure', cookie.httpOnly && 'HttpOnly'].filter(Boolean).join(' · ');

export function ResponseCookies(props: {cookies: Cookie[]}) {
    return <ReadOnlyTable headings={['Name', 'Value']} rows={props.cookies.map((c) => ({name: c.name, value: c.value, note: note(c)}))} menu={Menu.Text}/>;
}
