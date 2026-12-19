import {SettingId} from "../dialogs/dialogs";
import {Icon, IconBadge, IconName} from "../design-system";

// by the setting each stands for
const icons: Record<SettingId, IconName> = {
    [SettingId.Theme]: IconName.CircleHalf,
    [SettingId.Animations]: IconName.Sparkle,
    [SettingId.FollowRedirects]: IconName.Redirect,
    [SettingId.ReuseConnections]: IconName.Link,
    [SettingId.Retries]: IconName.Retry,
    [SettingId.Cookies]: IconName.Cookie,
    [SettingId.Timeout]: IconName.Timer,
    [SettingId.VerifyTls]: IconName.ShieldCheck,
};

export function SettingIcon(props: {id: SettingId}) {
    return (
        <IconBadge tone="muted">
            <Icon name={icons[props.id]}/>
        </IconBadge>
    );
}
