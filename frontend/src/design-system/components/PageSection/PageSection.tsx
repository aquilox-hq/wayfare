import {Text} from "../../primitives/Text";
import {Bar} from "../Bar";
import type {PageSectionProps} from "./PageSection.types";

/** A part of a page, such as an extension's, under its heading and a hairline. */
export function PageSection(props: PageSectionProps) {
    return (
        <Bar as="section" edge="top" class="flex flex-col gap-2 pt-4">
            <Text as="h4" variant="label" tone="muted">{props.title}</Text>
            {props.children}
        </Bar>
    );
}
