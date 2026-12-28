import {Match, Switch} from "solid-js";
import {clearHistory} from "../history/history";
import {clearRuns} from "../runner/keptRuns";
import {createCollection, createFolder, remove, removeCollection, removeFolder, renameCollection, renameFolder, switchCollection} from "../collections/collectionFiles";
import {Modal} from "../design-system";
import {quit} from "../shell/leaving";
import {MenuIcon} from "../shell/menus";
import {restartIntoUpdate} from "../updates/updates";
import {closeDialog, dialog, type Question, type RequestQuestion} from "./dialogs";
import {focusFolderRow} from "../collections/Sidebar";
import {CloseQuestion} from "./CloseQuestion";
import {ConfirmDelete, deleteCollectionMessage, deleteFolderMessage} from "./ConfirmDelete";
import {MoveForm} from "./MoveForm";
import {NameForm} from "./NameForm";
import {Notice} from "./Notice";
import {SignInForm} from "./SignInForm";
import {TextForm} from "./TextForm";

const titles: Record<Exclude<RequestQuestion['kind'], 'notice'>, string> = {
    save: 'Save request',
    rename: 'Rename request',
    move: 'Move request',
    delete: 'Delete request',
    close: 'Unsaved changes',
    newCollection: 'New collection',
    renameCollection: 'Rename collection',
    deleteCollection: 'Delete collection',
    newFolder: 'New folder',
    signIn: 'Auth',
    renameFolder: 'Rename folder',
    deleteFolder: 'Delete folder',
    clearHistory: 'Clear history',
    clearRuns: 'Clear runner history',
    restart: 'Restart to update',
    quit: 'Quit Wayfare',
};

/** The question asked, if it is of this kind; each part of the dialog reads its own. */
const asked = <K extends RequestQuestion['kind']>(kind: K) => (): Question<K> | undefined => {
    const question = dialog();
    return question?.kind === kind ? (question as Question<K>) : undefined;
};

/** Whatever the app needs to ask about a request. One dialog, so that one question can lead to the next. */
export function RequestDialog() {
    const naming = () => asked('save')() ?? asked('rename')();
    const moving = asked('move');
    const deleting = asked('delete');
    const newCollection = asked('newCollection');
    const newFolder = asked('newFolder');
    const signingIn = asked('signIn');
    const renamingFolder = asked('renameFolder');
    const deletingFolder = asked('deleteFolder');
    const renamingCollection = asked('renameCollection');
    const deletingCollection = asked('deleteCollection');
    const clearing = asked('clearHistory');
    const clearingRuns = asked('clearRuns');
    const restarting = asked('restart');
    const quitting = asked('quit');
    const notice = asked('notice');
    const closing = asked('close');
    const title = () => { const q = dialog(); return q?.kind === 'notice' ? q.title : titles[q?.kind ?? 'save']; };
    // A dialog that makes something, or is a form of its own, carries the icon of the menu item that
    // opens it; a short question about what is there (rename, move, delete) has none.
    const icon = () => {
        if (signingIn()) return MenuIcon.auth;
        if (newCollection()) return MenuIcon.newCollection;
        if (newFolder()) return MenuIcon.newFolder;
        return undefined;
    };

    return (
        <Modal title={title()} icon={icon()} open={dialog() !== null} onClose={closeDialog}>
            <Switch>
                <Match when={naming()}>{(question) => <NameForm question={question()}/>}</Match>
                <Match when={moving()}>{(question) => <MoveForm question={question()}/>}</Match>
                <Match when={deleting()}>
                    {(question) => <ConfirmDelete message={`Delete “${question().name}”? Its file is removed for good.`} run={() => remove(question().path)}/>}
                </Match>
                <Match when={newCollection()}>
                    <TextForm label="Collection name" action="Create" run={async (name) => {
                        const made = await createCollection(name);
                        closeDialog();
                        switchCollection(made); // which may ask about unsaved tabs
                    }}/>
                </Match>
                <Match when={newFolder()}>
                    {(question) => (
                        <TextForm label={`Folder name, in ${question().collection}`} action="Create" run={async (name) => {
                            await createFolder(question().collection, name);
                            closeDialog();
                        }}/>
                    )}
                </Match>
                <Match when={signingIn()}>{(question) => <SignInForm question={question()}/>}</Match>
                <Match when={renamingFolder()}>
                    {(question) => (
                        <TextForm label="Folder name" initial={question().name} action="Rename" run={async (name) => {
                            const next = await renameFolder(question().path, name);
                            closeDialog();
                            focusFolderRow(next);
                        }}/>
                    )}
                </Match>
                <Match when={deletingFolder()}>
                    {(question) => <ConfirmDelete message={deleteFolderMessage(question().path, question().name)} run={() => removeFolder(question().path)}/>}
                </Match>
                <Match when={renamingCollection()}>
                    {(question) => (
                        <TextForm label="Collection name" initial={question().name} action="Rename" run={async (name) => {
                            await renameCollection(question().name, name);
                            closeDialog();
                        }}/>
                    )}
                </Match>
                <Match when={deletingCollection()}>
                    {(question) => <ConfirmDelete message={deleteCollectionMessage(question().name)} run={() => removeCollection(question().name)}/>}
                </Match>
                <Match when={restarting()}>
                    {(question) => <ConfirmDelete message={question().message} action="Restart" run={restartIntoUpdate}/>}
                </Match>
                <Match when={quitting()}>
                    {(question) => <ConfirmDelete message={question().message} action="Quit" run={quit}/>}
                </Match>
                <Match when={clearing()}>
                    {(question) => (
                        <ConfirmDelete
                            message={`Clear the history of “${question().collection}”? Saved requests are kept.`}
                            action="Yes, Clear"
                            run={() => clearHistory(question().collection)}
                        />
                    )}
                </Match>
                <Match when={clearingRuns()}>
                    {(question) => (
                        <ConfirmDelete
                            message={`Clear the runner history of “${question().collection}”? This action cannot be undone.`}
                            action="Yes, Clear"
                            run={() => clearRuns(question().collection)}
                        />
                    )}
                </Match>
                <Match when={notice()}>{(question) => <Notice question={question()}/>}</Match>
                <Match when={closing()}>{(question) => <CloseQuestion question={question()}/>}</Match>
            </Switch>
        </Modal>
    );
}
