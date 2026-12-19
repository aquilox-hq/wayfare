import type {Suggestions} from "./createSuggestions";

export type VariableListProps = {
    suggestions: Suggestions;
    /** The field it is for: the list opens under it, or over it when there is no room. */
    field: () => HTMLElement;
};
