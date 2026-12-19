import type {Header} from "../../bindings/wayfare/internal/core/engine";
import {ReadOnlyTable} from "../design-system";
import {Menu} from "../shell/menus";

export function ResponseHeaders(props: {headers: Header[]}) {
    return <ReadOnlyTable headings={['Key', 'Value']} rows={props.headers.map((h) => ({name: h.key, value: h.value}))} menu={Menu.Text}/>;
}
