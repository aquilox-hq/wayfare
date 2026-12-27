import {Clipboard} from "@wailsio/runtime";
import {Button, Card, Text} from "../design-system";
import {failedWith} from "../lib/errors";

/** A command to run in a terminal, with a button that copies it. */
export function Command(props: {line: string; copyLabel: string; onError: (message: string) => void}) {
    const copy = () => void Clipboard.SetText(props.line).catch((error: unknown) => props.onError(failedWith('Could not copy.', error)));
    return (
        <Card surface="field" class="flex w-full items-center gap-3 p-2 pl-3">
            <Text as="code" variant="code-sm" select class="min-w-0 flex-1 break-all">{props.line}</Text>
            <Button size="sm" variant="outline" class="flex-none" aria-label={props.copyLabel} onClick={copy}>Copy</Button>
        </Card>
    );
}
