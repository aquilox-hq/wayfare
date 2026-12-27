import type {JSX} from "@solidjs/web";
import {Bar, Text} from "../design-system";

/** A part of an extension's page, under its heading. */
export function PageSection(props: {title: string; children: JSX.Element}) {
    return (
        <Bar as="section" edge="top" class="flex flex-col gap-2 pt-4">
            <Text as="h4" variant="label" tone="muted">{props.title}</Text>
            {props.children}
        </Bar>
    );
}
