import {render} from "@solidjs/web";
import "./design-system";
import {App} from "./App";
import {loadCollections} from "./collections/collections";
import {loadEnvironments} from "./environments/environments";
import {listenForMenus} from "./shell/menus";
import {loadSettings} from "./settings/settings";

render(() => <App/>, document.getElementById('root')!);
loadSettings();
loadCollections();
loadEnvironments();
listenForMenus();
