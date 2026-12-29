// The app's website with its wiki, and its pages on GitHub.
export const WEBSITE = 'https://wayfare.aquilox.com';

const REPOSITORY = 'https://github.com/aquilox-hq/wayfare';

export const SOURCE = REPOSITORY;
export const RELEASES = `${REPOSITORY}/releases`;
/** The page of one version, with its release notes. */
export const releasePage = (version: string) => `${RELEASES}/tag/v${version}`;
/** A page of the wiki, which shows the guide of that name in docs/. */
const wiki = (page: string) => `${WEBSITE}/wiki/${page}/`;
/** What the app keeps, and what it sends to whom. */
export const PRIVACY_POLICY = wiki('privacy');
export const CLI_GUIDE = wiki('cli');
export const SCRIPTS_GUIDE = wiki('scripts');
export const THEME_GUIDE = `${wiki('themes')}#making-a-theme`;
/** What AI agents can and cannot do. */
export const AGENT_SAFETY = wiki('agent-safety');
/** A new issue on the form for bugs (.github/ISSUE_TEMPLATE/bug.yml). */
export const REPORT_PROBLEM = `${REPOSITORY}/issues/new?template=bug.yml`;
