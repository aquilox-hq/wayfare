// The runs kept on disk, a summary of each: cleared, and written as a report.
// Go keeps them (RunService); the runner tabs are in runner.ts.
import {createSignal} from "solid-js";
import {RunService} from "../../bindings/wayfare/internal/services/runs";
import {Format} from "../../bindings/wayfare/internal/store/runs";
import {failed, openDialog} from "../dialogs/dialogs";

// Counts the times kept runs changed outside a runner tab, as they were cleared or an
// agent made one, for the lists of them to read again.
const [keptRunChanges, setKeptRunChanges] = createSignal(0);
export {keptRunChanges};

export const keptRunsChanged = () => setKeptRunChanges((n) => n + 1);

/** Forget every run kept for a collection. */
export async function clearRuns(collection: string) {
    await RunService.ClearRuns(collection);
    keptRunsChanged();
}

const reportNames: Record<Format, string> = {
    [Format.$zero]: '',
    [Format.FormatJSON]: 'JSON report',
    [Format.FormatJUnit]: 'JUnit XML report',
};
export const REPORT_FORMATS = [Format.FormatJSON, Format.FormatJUnit];
export const reportName = (format: Format) => reportNames[format];

/** Write a kept run as a report, asking where. */
export async function exportRun(collection: string, number: number, format: Format) {
    try {
        const path = await RunService.Export(collection, number, format);
        if (!path) return;
        openDialog({kind: 'notice', title: 'Run exported', message: `Run #${number} written to ${path}. It holds names, statuses, times and test results, not responses.`, notes: []});
    } catch (error) {
        failed('Export failed')(error);
    }
}
