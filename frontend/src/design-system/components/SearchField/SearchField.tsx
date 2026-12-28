import {Icon, IconName} from "../../icons/Icon";
import {Input} from "../Input";
import type {SearchFieldProps} from "./SearchField.types";

/** The field over a list that narrows it as you type: a magnifier, then the text. */
export function SearchField(props: SearchFieldProps) {
    return (
        <div class="relative">
            <Icon name={IconName.Search} size="sm" tone="muted" quiet class="pointer-events-none absolute inset-y-0 left-2.5 my-auto"/>
            <Input
                ref={props.ref}
                search
                iconRoom
                type="search"
                spellcheck="false"
                placeholder={props.label}
                aria-label={props.label}
                value={props.value}
                onInput={(e) => props.onInput(e.currentTarget.value)}
            />
        </div>
    );
}
