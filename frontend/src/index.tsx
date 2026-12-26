import {render} from "@solidjs/web";
import "./design-system";
import {App} from "./App";
import {loadCollections} from "./collections/collections";
import {loadEnvironments} from "./environments/environments";
import {openSession} from "./request/keeping";
import {listenForQuit} from "./shell/leaving";
import {listenForMenus} from "./shell/menus";
import {loadSettings} from "./settings/settings";
import {loadUpdates} from "./updates/updates";

render(() => <App/>, document.getElementById('root')!);
loadSettings();
loadCollections();
loadEnvironments();
loadUpdates();
listenForMenus();
listenForQuit();
openSession();
