import {Clipboard} from "@wailsio/runtime";
import {createMemo, createSignal, Show} from "solid-js";
import {Format} from "../../bindings/wayfare/internal/formats/envtransfer";
import {Button, CodeEditor, Dropdown, Field, Icon, IconName, Input, Separator, Text} from "../design-system";
import {errorSentence} from "../lib/errors";
import {formatJson} from "../lib/json";
import {
    environments, exportEnvironmentFile, exportEnvironmentText, importEnvironmentFile, importEnvironmentText, type Transferred,
} from "./environments";

/** What each format is called, in the order to show them, and what to know about it. */
const formats: {format: Format; label: string; note: string; placeholder: string}[] = [
    {
        format: Format.Wayfare,
        label: 'Wayfare',
        note: 'Wayfare\'s own JSON: every variable, with its off and secret marks.',
        placeholder: 'Paste a Wayfare environment (JSON)',
    },
    {
        format: Format.Postman,
        label: 'Postman',
        note: 'Postman environment JSON. Bruno reads and writes it too.',
        placeholder: 'Paste a Postman environment (JSON)',
    },
    {
        format: Format.Bruno,
        label: 'Bruno',
        note: 'Bruno\'s .bru environment file. It has no name of its own, so give one below.',
        placeholder: 'Paste a Bruno environment (.bru)',
    },
];

const labels = formats.map((f) => f.label);

/** The page for bringing environments in and taking them out, in the format of another tool. */
export function EnvironmentTransfer(props: {
    /** The environment to export, to start with. */
    id: string;
    onBack: () => void;
    /** An environment was added; the dialog shows it. */
    onImported: (added: Transferred) => void;
}) {
    const [label, setLabel] = createSignal(labels[0]);
    const current = () => formats.find((f) => f.label === label())!;
    const [text, setText] = createSignal('');
    // The two JSON formats are checked as they are written, so that a stray quote or comma shows before Import.
    const isJson = () => current().format !== Format.Bruno;
    const checked = createMemo(() => (isJson() && text().trim() ? formatJson(text()) : undefined));
    const problem = () => checked()?.problem;
    const line = (at: number) => text().slice(0, at).split('\n').length;
    const check = (source: string) => (source.trim() ? formatJson(source).problem : undefined);
    const [name, setName] = createSignal('');
    const [exportName, setExportName] = createSignal(environments().find((e) => e.id === props.id)?.name ?? environments()[0]?.name ?? '');
    const exportId = () => environments().find((e) => e.name === exportName())?.id ?? '';
    // what the last action did, and whether it went wrong
    const [result, setResult] = createSignal<{message: string; failed: boolean}>();
    const [busy, setBusy] = createSignal(false);

    // runs an action, and says how it went; the error is Go's own words
    const run = async (action: () => Promise<string | undefined>) => {
        setBusy(true);
        try {
            const message = await action();
            setResult(message ? {message, failed: false} : undefined);
        } catch (error) {
            setResult({message: errorSentence(error), failed: true});
        } finally {
            setBusy(false);
        }
    };

    const imported = (added: Transferred) => {
        props.onImported(added);
        return `Imported “${added.name}”. Make it active to fill its values in.`;
    };
    const importFile = () => run(async () => {
        const added = await importEnvironmentFile(current().format);
        return added ? imported(added) : undefined;
    });
    const importPasted = () => run(async () => {
        const added = await importEnvironmentText(current().format, text(), name());
        setText('');
        return imported(added);
    });
    const exportFile = () => run(async () => {
        const written = await exportEnvironmentFile(exportId(), current().format);
        return written ? `Written to ${written.path}. Secret values are left out; every other value is in the file.` : undefined;
    });
    const copy = () => run(async () => {
        await Clipboard.SetText(text());
        return 'Copied.';
    });
    const exportText = () => run(async () => {
        setText(await exportEnvironmentText(exportId(), current().format));
        return 'Shown in the box. Secret values are left out; every other value is in the text.';
    });

    return (
        <div class="flex h-120 flex-col gap-3 p-4">
            <div class="flex items-center gap-3">
                <Button variant="ghost" size="sm" onClick={props.onBack}>
                    <Icon name={IconName.CaretLeft} size="sm"/>
                    Environments
                </Button>
                <Text variant="small" tone="muted" class="ml-auto">Format</Text>
                <Dropdown label="Format" size="sm" class="w-32" value={label()} options={labels.map((value) => ({value}))} onChange={setLabel}/>
            </div>
            <div class="flex items-center gap-3">
                <Text as="p" variant="small" tone="faint" class="min-w-0 flex-1">{current().note}</Text>
                <Show when={isJson()}>
                    {/* it indents what it can read, and mends what JSON does not allow, such as a trailing comma */}
                    <Button size="sm" class="flex-none" disabled={!checked()?.text} onClick={() => { const pretty = checked()?.text; if (pretty) setText(pretty); }}>Prettify</Button>
                </Show>
                <Button size="sm" class="flex-none" disabled={busy() || !text()} onClick={() => void copy()}><Icon name={IconName.Copy} size="sm"/>Copy</Button>
            </div>
            <CodeEditor
                class="min-h-0 flex-1"
                label="Environment text"
                placeholder={current().placeholder}
                docKey={0}
                value={text()}
                language={isJson() ? 'json' : 'text'}
                check={isJson() ? check : undefined}
                onChange={setText}
            />
            <Show when={isJson() && text().trim()}>
                <Text as="p" variant="small" tone={problem() ? 'danger' : 'success'} role="status">
                    {problem() ? `Line ${line(problem()!.at)}: ${problem()!.message}` : 'Valid JSON'}
                </Text>
            </Show>
            <Show when={current().format === Format.Bruno}>
                <Field label="Name for the imported environment">
                    <Input value={name()} placeholder="Imported" onInput={(e) => setName(e.currentTarget.value)}/>
                </Field>
            </Show>
            <div class="flex items-center gap-2">
                <Button variant="primary" size="sm" disabled={busy() || !text().trim() || !!problem()} onClick={() => void importPasted()}><Icon name={IconName.Import} size="sm"/>Import text</Button>
                <Button size="sm" disabled={busy()} onClick={() => void importFile()}>Import from file…</Button>
                <Separator vertical class="mx-1 h-5"/>
                <Dropdown label="Environment to export" size="sm" class="min-w-0" value={exportName()} options={environments().map((e) => ({value: e.name}))} onChange={setExportName}/>
                <Button size="sm" disabled={busy() || !exportId()} onClick={() => void exportText()}>Show text</Button>
                <Button size="sm" disabled={busy() || !exportId()} onClick={() => void exportFile()}><Icon name={IconName.Export} size="sm"/>Export to file…</Button>
            </div>
            <Text
                as="p"
                variant="small"
                tone={result()?.failed ? 'danger' : 'muted'}
                select
                class="min-h-4 break-words"
                role={result()?.failed ? 'alert' : 'status'}
            >
                {result()?.message}
            </Text>
        </div>
    );
}
