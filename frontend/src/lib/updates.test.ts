import {describe, expect, it} from 'vitest';
import {Obstacle} from '../../bindings/wayfare/internal/core/updates';
import {State, type Status} from '../../bindings/wayfare/internal/services/updates';
import {holdsVersion, looksForUpdates, UpdateAction, updateView} from './updates';

const status = (change: Partial<Status>): Status => ({state: State.Idle, obstacle: Obstacle.$zero, version: '', notes: '', published: 0, percent: 0, problem: '', ...change});

describe('updateView', () => {
    it('offers a check until there is a new version, then the version', () => {
        expect(updateView(status({}))).toEqual({text: 'Updates', button: {label: 'Check for updates', action: UpdateAction.Check}});
        expect(updateView(status({state: State.Latest})).text).toBe('Wayfare is up to date.');
        expect(updateView(status({state: State.Available, version: '1.2.0'}))).toEqual({
            news: true, text: 'Wayfare 1.2.0 is here', button: {label: 'Update', action: UpdateAction.Download},
        });
    });

    it('says that it checks, with nothing to do meanwhile', () => {
        expect(updateView(status({state: State.Checking}))).toEqual({text: 'Checking for updates…', button: {label: 'Check for updates'}});
    });

    it('gives the way to stop a download, and to restart after it', () => {
        expect(updateView(status({state: State.Downloading, version: '1.2.0', percent: 42}))).toEqual({news: true, text: 'Wayfare 1.2.0 is here', button: {label: 'Cancel', action: UpdateAction.Cancel}});
        expect(updateView(status({state: State.Ready})).button?.action).toBe(UpdateAction.Restart);
    });

    it('says why something failed, and tries the same again', () => {
        const check = updateView(status({state: State.CheckFailed, problem: 'could not reach GitHub: no such host'}));
        expect(check).toEqual({problem: 'Update check failed. Could not reach GitHub: no such host.', button: {label: 'Try again', action: UpdateAction.Check}});
        expect(updateView(status({state: State.DownloadFailed, problem: 'the disk is full'})).button?.action).toBe(UpdateAction.Download);
    });

    it('gives the command of a system package', () => {
        const available = {state: State.Available, version: '1.2.0'};
        const deb = updateView(status({...available, obstacle: Obstacle.Deb}));
        expect(deb.command).toBe('sudo apt install ./wayfare-v1.2.0-linux-amd64.deb');
        expect(deb.button?.action).toBe(UpdateAction.Releases);
        expect(updateView(status({...available, obstacle: Obstacle.RPM})).command).toBe('sudo dnf install ./wayfare-v1.2.0-linux-x86_64.rpm');
    });

    it('only asks to move a Mac app that is not in its place', () => {
        const view = updateView(status({state: State.Available, version: '1.2.0', obstacle: Obstacle.Translocated}));
        expect(view.note).toContain('Applications folder');
        expect(view.button).toBeUndefined();
    });

    it('holds a version from the download until the restart', () => {
        const holding = Object.values(State).filter((state) => holdsVersion(status({state})));
        expect(holding).toEqual([State.Downloading, State.Ready]);
    });

    it('offers nothing where the app never updates itself', () => {
        for (const obstacle of [Obstacle.NotRelease, Obstacle.Flatpak]) {
            expect(updateView(status({obstacle})).button).toBeUndefined();
            expect(looksForUpdates(status({obstacle}))).toBe(false);
        }
        expect(looksForUpdates(status({obstacle: Obstacle.Deb}))).toBe(true);
    });
});
