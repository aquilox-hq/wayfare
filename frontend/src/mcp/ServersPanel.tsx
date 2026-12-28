import {For, Show} from "solid-js";
import {ActionList, ActionRow, Button, createKeepingFocus, EmptyState, Hint, Input, PageSection, Text} from "../design-system";
import {allowMoreSends, allowServer, mcp, removeServer} from "./mcp";

/** Which servers agents may send to, those they were refused, and how much they sent. */
export function ServersPanel(props: {shown: boolean}) {
    let panel!: HTMLDivElement;
    let field!: HTMLInputElement;
    // a row goes as its button is pressed
    const keepingFocus = createKeepingFocus(() => props.shown, () => panel);
    const asked = () => mcp()?.asked ?? [];
    const servers = () => mcp()?.servers ?? [];
    const sent = () => mcp()?.sent ?? 0;

    const add = async () => {
        const server = field.value.trim();
        // what was refused stays in the field, to be corrected
        if (server && await allowServer(server)) field.value = '';
    };

    return (
        <div ref={panel} class="flex flex-col gap-4">
            <Show when={asked().length}>
                <section class="flex flex-col gap-2">
                    <Text as="h4" variant="label" tone="warning">Asked for</Text>
                    <Text as="p" tone="muted">Agents want to send to these, and may not yet. Allow only a server that you know: an agent can be misled by what it reads.</Text>
                    <ActionList>
                        <For each={asked()}>
                            {(server) => (
                                <ActionRow as="li" title={<Text variant="code" select class="break-all">{server}</Text>}>
                                    <Button size="sm" variant="outline" aria-label={`Dismiss ${server}`} onClick={() => void keepingFocus(() => removeServer(server))}>Dismiss</Button>
                                    <Button size="sm" variant="outline" aria-label={`Allow ${server}`} onClick={() => void keepingFocus(() => allowServer(server))}>Allow</Button>
                                </ActionRow>
                            )}
                        </For>
                    </ActionList>
                </section>
            </Show>

            <section class="flex flex-col gap-2">
                <Text as="h4" variant="label" tone="muted">Agents may send to</Text>
                <Show when={servers().length} fallback={<EmptyState>No servers, so agents cannot send anything.</EmptyState>}>
                    <ActionList>
                        <For each={servers()}>
                            {(server) => (
                                <ActionRow as="li" title={<Text variant="code" select class="break-all">{server}</Text>}>
                                    <Button size="sm" variant="outline" aria-label={`Remove ${server}`} onClick={() => void keepingFocus(() => removeServer(server))}>Remove</Button>
                                </ActionRow>
                            )}
                        </For>
                    </ActionList>
                </Show>
                <form class="flex items-center gap-2" onSubmit={(e) => { e.preventDefault(); void add(); }}>
                    <Input ref={(el: HTMLInputElement) => { field = el; }} short class="min-w-0 flex-1" aria-label="Server to allow" placeholder="https://api.example.com"/>
                    <Button type="submit" size="sm" variant="outline" class="flex-none">Allow</Button>
                </form>
                <Hint>Any other server is refused, and so is one named in a protected environment, even if it is here. localhost is this computer.</Hint>
            </section>

            <PageSection title="Limit">
                <ActionList>
                    <ActionRow
                        as="li"
                        title={`${sent().toLocaleString()} of ${(mcp()?.maxSent ?? 0).toLocaleString()} requests sent in the last hour`}
                        about="It stops an agent that is caught in a loop. Allow more starts the count again."
                    >
                        <Button size="sm" variant="outline" disabled={!sent()} onClick={() => void allowMoreSends()}>Allow more</Button>
                    </ActionRow>
                </ActionList>
            </PageSection>
        </div>
    );
}
