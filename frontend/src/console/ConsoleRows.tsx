import type {JSX} from "@solidjs/web";
import {createMemo, createSignal, For, Match, Show, Switch} from "solid-js";
import {Kind} from "../../bindings/wayfare/internal/core/bodytools";
import {Level} from "../../bindings/wayfare/internal/core/script";
import type {Failure} from "../../bindings/wayfare/internal/core/engine";
import {Card, CodeEditor, CountChip, Disclosure, MethodTag, Pill, rowMark, Separator, Text} from "../design-system";
import {bodyType, byteLength, type ConsoleRow, cutNote, type Entry, exchanges, isCut, LEVEL_TONES, logTime, type Message, RowKind, sentBy} from "../lib/console";
import {formatSize, formatTime, statusVariant} from "../lib/format";
import type {Method} from "../lib/method";
import {layOut} from "../lib/pretty";
import {countTests, countText, testsStatus} from "../lib/tests";
import {TestRow} from "../response/ResponseTests";
import {Menu} from "../shell/menus";

/** The id of the part a request row opens, which its Disclosure names. */
const detailId = (entry: Entry) => `console-entry-${entry.id}`;

/** When a send started, at the start of each of its rows: 12 characters, which take about 83px. */
function Time(props: {entry: Entry}) {
    return <Text variant="code-dense" tone="faint" class="w-22 flex-none whitespace-nowrap">{logTime(props.entry.at)}</Text>;
}

/** One row of the console, of any kind. */
export function ConsoleRowView(props: {row: ConsoleRow; open: boolean; onToggle: () => void}) {
    return (
        <Switch>
            <Match when={props.row.kind === RowKind.Request && props.row}>
                {(row) => <RequestRow entry={row().entry} open={props.open} onToggle={props.onToggle}/>}
            </Match>
            <Match when={props.row.kind !== RowKind.Request && props.row}>
                {(row) => (
                    <li class="flex items-baseline gap-2 px-3 py-px">
                        <Time entry={row().entry}/>
                        <LineLabel row={row()}/>
                        <Text as="span" variant="code-dense" tone="muted" select class="min-w-0 flex-1 break-words whitespace-pre-wrap" data-menu={Menu.Text}>
                            {row().text}
                        </Text>
                    </li>
                )}
            </Match>
        </Switch>
    );
}

/** A row of a script's: a line it wrote, or its error. */
type LineRow = Exclude<ConsoleRow, {kind: RowKind.Request}>;

/** What wrote a line, and how: "log Before", "warn Tests", "error Tests". A script's error reads as an error line. */
function LineLabel(props: {row: LineRow}) {
    const level = () => (props.row.kind === RowKind.Log ? props.row.level : Level.LevelError);
    return (
        <>
            <Text variant="code-dense" tone={LEVEL_TONES[level()] ?? 'faint'} class="w-10 flex-none">{level()}</Text>
            <Text variant="code-dense" tone="faint" class="w-12 flex-none">{props.row.script}</Text>
        </>
    );
}

/**
 * A send: its method and address, who sent it, then how it went. It opens to show what went
 * each way. One that failed lies on the failed ground, as a run's failed step
 * does, and says why at the foot of what it opens to.
 */
function RequestRow(props: {entry: Entry; open: boolean; onToggle: () => void}) {
    const response = () => props.entry.response;

    return (
        <li
            class={['flex flex-col', response().failure ? rowMark('failed') : '']}
            data-menu={Menu.Console}
            data-target={String(props.entry.id)}
        >
            <div class="flex h-4.5 items-center gap-2 px-3">
                <Time entry={props.entry}/>
                <Disclosure open={props.open} controls={detailId(props.entry)} onToggle={props.onToggle} class="flex-1">
                    <span class="flex min-w-0 flex-1 items-center gap-2">
                        <MethodTag method={props.entry.method as Method} width="sm" dense/>
                        <Text variant="code-dense" select class="min-w-0 flex-1 truncate">{props.entry.url}</Text>
                    </span>
                </Disclosure>
                <Pill variant={props.entry.agent ? 'accent' : 'muted'} dense title={sentBy(props.entry.agent)} class="max-w-40">
                    <span class="truncate">{sentBy(props.entry.agent)}</span>
                </Pill>
                <TestsChip entry={props.entry}/>
                <Show
                    when={response().failure}
                    fallback={
                        <>
                            <Text variant="code-dense" tone={statusVariant(response().status)} class="flex-none">{response().line}</Text>
                            <Text variant="code-dense" tone="muted" class="w-16 flex-none text-right">{formatTime(response().duration)}</Text>
                            <Text variant="code-dense" tone="muted" class="w-16 flex-none text-right">{formatSize(response().size)}</Text>
                        </>
                    }
                >
                    {(failure) => <Text variant="code-dense" tone="danger" class="flex-none">{failure().title}</Text>}
                </Show>
            </div>
            <Show when={props.open}>
                <EntryDetail entry={props.entry}/>
            </Show>
        </li>
    );
}

/** How a send's tests went, such as "3/4", tinted as the response's Tests tab is; nothing if none ran. */
function TestsChip(props: {entry: Entry}) {
    const count = () => countTests(props.entry.results);
    return (
        <Show when={count().total}>
            <CountChip count={countText(count())} status={testsStatus(count(), !!props.entry.testsError)}/>
        </Show>
    );
}

/**
 * Each request that went on the wire, and its answer, as HTTP text; then the
 * tests its scripts ran; then, for a send that failed, why. A failed send may end in a request with no answer, or
 * show only the request it would have sent.
 */
function EntryDetail(props: {entry: Entry}) {
    const found = () => exchanges(props.entry);
    const last = (i: number) => i === found().length - 1;

    return (
        <div id={detailId(props.entry)} class="flex flex-col gap-2 pt-1 pr-3 pb-2 pl-31">
            <For each={found()}>
                {(exchange, i) => (
                    <div class="flex flex-col gap-1">
                        <Show when={found().length > 1}>
                            <Text variant="label" tone="muted">{`Request ${i() + 1} of ${found().length}`}</Text>
                        </Show>
                        <Block id={`${detailId(props.entry)}-${i()}-request`} title="Request" message={exchange.request}>
                            <Show when={i() === 0 && isCut(props.entry.body, props.entry.bodySize)}>
                                <Note>{cutNote(byteLength(props.entry.body), props.entry.bodySize)}</Note>
                            </Show>
                        </Block>
                        <Show when={exchange.response}>
                            {(response) => (
                                <Block id={`${detailId(props.entry)}-${i()}-response`} title="Response" message={response()} folded>
                                    <Show when={last(i()) && !props.entry.response.failure}>
                                        <ResponseNote entry={props.entry}/>
                                    </Show>
                                </Block>
                            )}
                        </Show>
                    </div>
                )}
            </For>
            <Show when={props.entry.results?.length}>
                <div class="flex flex-col gap-0.5">
                    <Text variant="label" tone="muted">Tests</Text>
                    <ul class="flex flex-col gap-0.5">
                        <For each={props.entry.results}>{(test) => <TestRow test={test} dense/>}</For>
                    </ul>
                </div>
            </Show>
            <Show when={props.entry.response.failure}>
                {(failure) => <FailureNote failure={failure()}/>}
            </Show>
        </div>
    );
}

/** Why the body under the response is not all of it, if it is not. */
function ResponseNote(props: {entry: Entry}) {
    const response = () => props.entry.response;
    return (
        <Switch>
            <Match when={response().kind !== Kind.KindText && response().size}>
                <Note>{`The body is not text (${formatSize(response().size)}), so it is not shown here. The response pane shows it.`}</Note>
            </Match>
            <Match when={response().shown < response().size}>
                <Note>{cutNote(response().shown, response().size)}</Note>
            </Match>
        </Switch>
    );
}

/** Why a send failed: its title, what to do, and the technical reason if there is one. */
function FailureNote(props: {failure: Failure}) {
    return (
        <div class="flex flex-col gap-0.5" data-menu={Menu.Text}>
            <Text variant="label" tone="danger">{props.failure.title}</Text>
            <Text as="p" variant="small" tone="danger" select class="break-words">{props.failure.message}</Text>
            <Show when={props.failure.detail}>
                <Text as="p" variant="code-sm" tone="muted" select class="break-words">{props.failure.detail}</Text>
            </Show>
        </div>
    );
}

let docKeys = 0;

/**
 * A titled box holding an HTTP message, with any note on it under it. Its line
 * and headers are text a developer copies, each header's name coloured as a
 * JSON key is; the body is laid out for its type (JSON indented, markup and
 * forms a part to a line) and coloured by the editor. Its title folds it, each
 * box on its own; it starts open unless `folded`, as a response does, which can
 * be long, so the request stays in view. Only an open box lays out and colours its body: a row's boxes
 * exist only while it is opened, and a folded box drops its editor.
 */
function Block(props: {id: string; title: string; message: Message; folded?: boolean; children?: JSX.Element}) {
    const [open, setOpen] = createSignal(() => !props.folded);
    return (
        <div class="flex flex-col gap-0.5">
            <Disclosure open={open()} controls={props.id} onToggle={() => setOpen(!open())} class="self-start">
                <Text variant="label" tone="muted">{props.title}</Text>
            </Disclosure>
            <Show when={open()}>
                <div id={props.id} class="flex flex-col gap-0.5">
                    <Card surface="field" class="flex flex-col gap-1 px-2 py-1">
                        <Text as="div" variant="code-sm" select class="flex flex-col break-all" data-menu={Menu.Text}>
                            <span>{props.message.line}</span>
                            <For each={props.message.headers}>
                                {(header) => (
                                    <span>
                                        <Text tone="info">{header.key}</Text>
                                        <Text tone="faint">: </Text>
                                        <Text tone="muted">{header.value}</Text>
                                    </span>
                                )}
                            </For>
                        </Text>
                        <Show when={props.message.body}>
                            <Separator/>
                            <MessageBody title={props.title} message={props.message}/>
                        </Show>
                    </Card>
                    {props.children}
                </div>
            </Show>
        </div>
    );
}

/** A message's body, laid out for its type and coloured; made when its box opens. */
function MessageBody(props: {title: string; message: Message}) {
    // a message never changes, so its editor keeps one key
    const body = createMemo(() => ({...layOut(props.message.body, bodyType(props.message)), key: ++docKeys}));
    return <CodeEditor label={`${props.title} body`} docKey={body().key} value={body().text} language={body().language} readOnly dense/>;
}

function Note(props: {children: string}) {
    return <Text as="p" variant="small" tone="faint">{props.children}</Text>;
}
