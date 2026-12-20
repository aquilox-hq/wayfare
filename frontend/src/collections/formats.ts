// The formats a collection is imported from and exported to, as the dialogs name them.
import {Format} from "../../bindings/wayfare/internal/services/collections";

export type Choice = {format: Format; label: string; note: string; drop: string};

export const IMPORTS: Choice[] = [
    {format: Format.FormatWayfare, label: 'Wayfare', note: 'A collection exported from Wayfare, with its environments.', drop: 'Drop a .json file here.'},
    {format: Format.FormatPostman, label: 'Postman collection', note: 'Version 2.0 or 2.1. Its environments are separate files: import them as Postman environment.', drop: 'Drop a .json file here.'},
    {format: Format.FormatPostmanEnvironment, label: 'Postman environment', note: 'Added to your environments.', drop: 'Drop a .json file here.'},
    {format: Format.FormatOpenAPI, label: 'OpenAPI 3', note: 'A request for each path, and an environment for the server and sign-in values.', drop: 'Drop a JSON or YAML file here.'},
    {format: Format.FormatBruno, label: 'Bruno', note: 'Exported from Bruno with Share, Single File (YAML), with its environments. Scripts are left out.', drop: 'Drop a .yml file here.'},
];

export const EXPORTS: Choice[] = [
    {format: Format.FormatWayfare, label: 'Wayfare', note: 'Every environment goes with it, with every value but Secret ones. Keep the file private.', drop: ''},
    {format: Format.FormatPostman, label: 'Postman collection', note: 'Version 2.1, without environments. Scripts using wa.* will not run in Postman.', drop: ''},
];

/** The choice of a label, or else the first. */
export const choiceOf = (choices: Choice[], label: string) => choices.find((c) => c.label === label) ?? choices[0];
