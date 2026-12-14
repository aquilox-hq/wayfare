import {SettingId} from "../../dialogs";
import {Icon, IconName} from "../../design-system";

// by the setting each stands for
const icons: Record<SettingId, IconName> = {
    [SettingId.Theme]: IconName.CircleHalf,
    [SettingId.Animations]: IconName.Sparkle,
    [SettingId.ShowTiming]: IconName.Waterfall,
    [SettingId.FollowRedirects]: IconName.Redirect,
    [SettingId.ReuseConnections]: IconName.Link,
    [SettingId.Retries]: IconName.Retry,
    [SettingId.Cookies]: IconName.Cookie,
    [SettingId.Timeout]: IconName.Timer,
    [SettingId.VerifyTls]: IconName.ShieldCheck,
};

export function SettingIcon(props: {id: SettingId}) {
    return (
        <span class="flex size-7 flex-none items-center justify-center rounded-md bg-muted/15 text-muted">
            <Icon name={icons[props.id]}/>
        </span>
    );
}
