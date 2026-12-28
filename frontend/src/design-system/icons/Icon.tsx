import {textLook, type TextTone} from "../primitives/Text";
import {For} from "solid-js";
import type {JSX} from "@solidjs/web";

/**
 * Lucide icons (ISC, lucide.dev): a 1.5px line on a 24 grid, round ends and joins.
 * Bold is the same line at 2.25px, for ticks and crosses that must stay clear when small.
 * To add one, copy its shapes from the `lucide-static` package (circles and rects as paths).
 */
export enum IconName {
    Folder = "Folder",
    FolderPlus = "FolderPlus",
    Library = "Library",
    History = "History",
    Export = "Export",
    Import = "Import",
    Close = "Close",
    CloseSquare = "CloseSquare",
    CaretDown = "CaretDown",
    CaretRight = "CaretRight",
    CaretLeft = "CaretLeft",
    Play = "Play",
    Stop = "Stop",
    Scissors = "Scissors",
    Copy = "Copy",
    Duplicate = "Duplicate",
    Paste = "Paste",
    SelectAll = "SelectAll",
    Plus = "Plus",
    OpenOut = "OpenOut",
    ArrowOut = "ArrowOut",
    Upgrade = "Upgrade",
    Save = "Save",
    Rename = "Rename",
    Move = "Move",
    Terminal = "Terminal",
    Blocks = "Blocks",
    Plug = "Plug",
    Path = "Path",
    StackPlus = "StackPlus",
    Trash = "Trash",
    Settings = "Settings",
    Guide = "Guide",
    Layers = "Layers",
    Keyboard = "Keyboard",
    PanelTop = "PanelTop",
    PanelLeft = "PanelLeft",
    Globe = "Globe",
    Palette = "Palette",
    Sun = "Sun",
    Moon = "Moon",
    Sliders = "Sliders",
    Info = "Info",
    Eye = "Eye",
    EyeSlash = "EyeSlash",
    Lock = "Lock",
    Braces = "Braces",
    Ban = "Ban",
    User = "User",
    Key = "Key",
    Ticket = "Ticket",
    ShieldCheck = "ShieldCheck",
    Warning = "Warning",
    Paperclip = "Paperclip",
    File = "File",
    FileUp = "FileUp",
    Spinner = "Spinner",
    Send = "Send",
    Expand = "Expand",
    Search = "Search",
    Filter = "Filter",
    CaretUp = "CaretUp",
    Dots = "Dots",
    Menu = "Menu",
    Grip = "Grip",
    Minus = "Minus",
    Square = "Square",
    Indent = "Indent",
    Check = "Check",
    CheckBold = "CheckBold",
    CloseBold = "CloseBold",
    WarningBold = "WarningBold",
}

const SHAPES: Record<IconName, string[]> = {
    [IconName.Palette]: ["M12 22a1 1 0 0 1 0-20 10 9 0 0 1 10 9 5 5 0 0 1-5 5h-2.25a1.75 1.75 0 0 0-1.4 2.8l.3.4a1.75 1.75 0 0 1-1.4 2.8z", "M13.5 6.5h.01", "M17.5 10.5h.01", "M6.5 12.5h.01", "M8.5 7.5h.01"],
    [IconName.Plug]: ["M12 22v-5", "M9 8V2", "M15 8V2", "M18 8v5a4 4 0 0 1-4 4h-4a4 4 0 0 1-4-4V8Z"],
    [IconName.Folder]: ["M3 6a1 1 0 0 1 1-1h5l2 2h9a1 1 0 0 1 1 1v10a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1Z"],
    [IconName.FolderPlus]: ["M12 10v6", "M9 13h6", "M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"],
    [IconName.Library]: ["m16 6 4 14", "M12 6v14", "M8 8v12", "M4 4v16"],
    [IconName.History]: ["M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8", "M3 3v5h5", "M12 7v5l4 2"],
    [IconName.Export]: ["M12 3v12", "m17 8-5-5-5 5", "M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"],
    [IconName.Import]: ["M12 15V3", "M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4", "m7 10 5 5 5-5"],
    [IconName.Close]: ["M18 6 6 18", "m6 6 12 12"],
    [IconName.CloseSquare]: ["M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1 -2 2h-14a2 2 0 0 1 -2 -2v-14a2 2 0 0 1 2 -2z", "m15 9-6 6", "m9 9 6 6"],
    [IconName.CaretDown]: ["m6 9 6 6 6-6"],
    [IconName.CaretUp]: ["m18 15-6-6-6 6"],
    [IconName.CaretRight]: ["m9 18 6-6-6-6"],
    [IconName.CaretLeft]: ["m15 18-6-6 6-6"],
    [IconName.Play]: ["M5 5a2 2 0 0 1 3.008-1.728l11.997 6.998a2 2 0 0 1 .003 3.458l-12 7A2 2 0 0 1 5 19z"],
    [IconName.Stop]: ["M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1 -2 2h-14a2 2 0 0 1 -2 -2v-14a2 2 0 0 1 2 -2z"],
    [IconName.Scissors]: ["M3 6a3 3 0 1 0 6 0a3 3 0 1 0 -6 0", "M8.12 8.12 12 12", "M20 4 8.12 15.88", "M3 18a3 3 0 1 0 6 0a3 3 0 1 0 -6 0", "M14.8 14.8 20 20"],
    [IconName.Copy]: ["M10 8h10a2 2 0 0 1 2 2v10a2 2 0 0 1 -2 2h-10a2 2 0 0 1 -2 -2v-10a2 2 0 0 1 2 -2z", "M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"],
    [IconName.Duplicate]: ["M15 12L15 18", "M12 15L18 15", "M10 8h10a2 2 0 0 1 2 2v10a2 2 0 0 1 -2 2h-10a2 2 0 0 1 -2 -2v-10a2 2 0 0 1 2 -2z", "M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"],
    [IconName.Paste]: ["M12 14h8", "M16 4h2a2 2 0 0 1 2 2v2.37", "m17 17 3-3-3-3", "M8 4H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-.37", "M9 2h6a1 1 0 0 1 1 1v2a1 1 0 0 1 -1 1h-6a1 1 0 0 1 -1 -1v-2a1 1 0 0 1 1 -1z"],
    [IconName.SelectAll]: ["M5 3a2 2 0 0 0-2 2", "M19 3a2 2 0 0 1 2 2", "M21 19a2 2 0 0 1-2 2", "M5 21a2 2 0 0 1-2-2", "M9 3h1", "M9 21h1", "M14 3h1", "M14 21h1", "M3 9v1", "M21 9v1", "M3 14v1", "M21 14v1"],
    [IconName.Plus]: ["M5 12h14", "M12 5v14"],
    [IconName.OpenOut]: ["M15 3h6v6", "M10 14 21 3", "M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"],
    [IconName.ArrowOut]: ["M7 7h10v10", "M7 17 17 7"],
    [IconName.Upgrade]: ["M2 12a10 10 0 1 0 20 0a10 10 0 1 0 -20 0", "m16 12-4-4-4 4", "M12 16V8"],
    [IconName.Save]: ["M15.2 3a2 2 0 0 1 1.4.6l3.8 3.8a2 2 0 0 1 .6 1.4V19a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z", "M17 21v-7a1 1 0 0 0-1-1H8a1 1 0 0 0-1 1v7", "M7 3v4a1 1 0 0 0 1 1h7"],
    [IconName.Rename]: ["M21.174 6.812a1 1 0 0 0-3.986-3.987L3.842 16.174a2 2 0 0 0-.5.83l-1.321 4.352a.5.5 0 0 0 .623.622l4.353-1.32a2 2 0 0 0 .83-.497z", "m15 5 4 4"],
    [IconName.Move]: ["M5 12h14", "m12 5 7 7-7 7"],
    [IconName.Terminal]: ["M12 19h8", "m4 17 6-6-6-6"],
    [IconName.Blocks]: ["M15 3h5a1 1 0 0 1 1 1v5a1 1 0 0 1 -1 1h-5a1 1 0 0 1 -1 -1v-5a1 1 0 0 1 1 -1z", "M10 21V8a1 1 0 0 0-1-1H4a1 1 0 0 0-1 1v12a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1v-5a1 1 0 0 0-1-1H3"],
    [IconName.Path]: ["M9 17H7A5 5 0 0 1 7 7h2", "M15 7h2a5 5 0 1 1 0 10h-2", "M8 12L16 12"],
    [IconName.StackPlus]: ["M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1 -2 2h-14a2 2 0 0 1 -2 -2v-14a2 2 0 0 1 2 -2z", "M8 12h8", "M12 8v8"],
    [IconName.Trash]: ["M10 11v6", "M14 11v6", "M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6", "M3 6h18", "M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"],
    [IconName.Settings]: ["M9.671 4.136a2.34 2.34 0 0 1 4.659 0 2.34 2.34 0 0 0 3.319 1.915 2.34 2.34 0 0 1 2.33 4.033 2.34 2.34 0 0 0 0 3.831 2.34 2.34 0 0 1-2.33 4.033 2.34 2.34 0 0 0-3.319 1.915 2.34 2.34 0 0 1-4.659 0 2.34 2.34 0 0 0-3.32-1.915 2.34 2.34 0 0 1-2.33-4.033 2.34 2.34 0 0 0 0-3.831A2.34 2.34 0 0 1 6.35 6.051a2.34 2.34 0 0 0 3.319-1.915", "M9 12a3 3 0 1 0 6 0a3 3 0 1 0 -6 0"],
    [IconName.Guide]: ["M12 5v16", "M20.001 19A2 2 0 0 0 22 17V5a2 2 0 0 0-1.999-2L16 3.002A5 5 0 0 0 12 5a5 5 0 0 0-4-2H4a2 2 0 0 0-2 2v12a2 2 0 0 0 1.999 2H8a5 5 0 0 1 4 2 5 5 0 0 1 4-2z"],
    [IconName.Layers]: ["M12.83 2.18a2 2 0 0 0-1.66 0L2.6 6.08a1 1 0 0 0 0 1.83l8.58 3.91a2 2 0 0 0 1.66 0l8.58-3.9a1 1 0 0 0 0-1.83z", "M2 12a1 1 0 0 0 .58.91l8.6 3.91a2 2 0 0 0 1.65 0l8.58-3.9A1 1 0 0 0 22 12", "M2 17a1 1 0 0 0 .58.91l8.6 3.91a2 2 0 0 0 1.65 0l8.58-3.9A1 1 0 0 0 22 17"],
    [IconName.Keyboard]: ["M10 8h.01", "M12 12h.01", "M14 8h.01", "M16 12h.01", "M18 8h.01", "M6 8h.01", "M7 16h10", "M8 12h.01", "M4 4h16a2 2 0 0 1 2 2v12a2 2 0 0 1 -2 2h-16a2 2 0 0 1 -2 -2v-12a2 2 0 0 1 2 -2z"],
    [IconName.PanelTop]: ["M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z", "M3 9h18"],
    [IconName.PanelLeft]: ["M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z", "M9 3v18"],
    [IconName.Globe]: ["M2 12a10 10 0 1 0 20 0a10 10 0 1 0 -20 0", "M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20", "M2 12h20"],
    [IconName.Sun]: ["M8 12a4 4 0 1 0 8 0a4 4 0 1 0 -8 0", "M12 2v2", "M12 20v2", "m4.93 4.93 1.41 1.41", "m17.66 17.66 1.41 1.41", "M2 12h2", "M20 12h2", "m6.34 17.66-1.41 1.41", "m19.07 4.93-1.41 1.41"],
    [IconName.Moon]: ["M20.985 12.486a9 9 0 1 1-9.473-9.472c.405-.022.617.46.402.803a6 6 0 0 0 8.268 8.268c.344-.215.825-.004.803.401"],
    [IconName.Sliders]: ["M14 17H5", "M19 7h-9", "M14 17a3 3 0 1 0 6 0a3 3 0 1 0 -6 0", "M4 7a3 3 0 1 0 6 0a3 3 0 1 0 -6 0"],
    [IconName.Info]: ["M2 12a10 10 0 1 0 20 0a10 10 0 1 0 -20 0", "M12 16v-4", "M12 8h.01"],
    [IconName.Eye]: ["M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0", "M9 12a3 3 0 1 0 6 0a3 3 0 1 0 -6 0"],
    [IconName.EyeSlash]: ["M10.733 5.076a10.744 10.744 0 0 1 11.205 6.575 1 1 0 0 1 0 .696 10.8 10.8 0 0 1-1.444 2.49", "M14.084 14.158a3 3 0 0 1-4.242-4.242", "M17.479 17.499a10.75 10.75 0 0 1-15.417-5.151 1 1 0 0 1 0-.696 10.75 10.75 0 0 1 4.446-5.143", "m2 2 20 20"],
    [IconName.Lock]: ["M5 11h14a2 2 0 0 1 2 2v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-7a2 2 0 0 1 2-2z", "M7 11V7a5 5 0 0 1 10 0v4"],
    [IconName.Braces]: ["M8 3H7a2 2 0 0 0 -2 2v5a2 2 0 0 1 -2 2a2 2 0 0 1 2 2v5a2 2 0 0 0 2 2h1", "M16 21h1a2 2 0 0 0 2 -2v-5a2 2 0 0 1 2 -2a2 2 0 0 1 -2 -2V5a2 2 0 0 0 -2 -2h-1"],
    [IconName.Ban]: ["M2 12a10 10 0 1 0 20 0a10 10 0 1 0 -20 0", "m4.9 4.9 14.2 14.2"],
    [IconName.User]: ["M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2", "M8 7a4 4 0 1 0 8 0a4 4 0 1 0 -8 0"],
    [IconName.Key]: ["M2.586 17.414A2 2 0 0 0 2 18.828V21a1 1 0 0 0 1 1h3a1 1 0 0 0 1-1v-1a1 1 0 0 1 1-1h1a1 1 0 0 0 1-1v-1a1 1 0 0 1 1-1h.172a2 2 0 0 0 1.414-.586l.814-.814a6.5 6.5 0 1 0-4-4z", "M16.5 7.5h.01"],
    [IconName.Ticket]: ["M2 9a3 3 0 0 1 0 6v2a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-2a3 3 0 0 1 0-6V7a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2Z", "M13 5v2", "M13 17v2", "M13 11v2"],
    [IconName.ShieldCheck]: ["M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z", "m9 12 2 2 4-4"],
    [IconName.Warning]: ["m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3", "M12 9v4", "M12 17h.01"],
    [IconName.Paperclip]: ["m16 6-8.414 8.586a2 2 0 0 0 2.829 2.829l8.414-8.586a4 4 0 1 0-5.657-5.657l-8.379 8.551a6 6 0 1 0 8.485 8.485l8.379-8.551"],
    [IconName.File]: ["M6 22a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h8a2.4 2.4 0 0 1 1.704.706l3.588 3.588A2.4 2.4 0 0 1 20 8v12a2 2 0 0 1-2 2z", "M14 2v5a1 1 0 0 0 1 1h5"],
    [IconName.FileUp]: ["M6 22a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h8a2.4 2.4 0 0 1 1.704.706l3.588 3.588A2.4 2.4 0 0 1 20 8v12a2 2 0 0 1-2 2z", "M14 2v5a1 1 0 0 0 1 1h5", "M12 12v6", "m15 15-3-3-3 3"],
    [IconName.Spinner]: ["M21 12a9 9 0 1 1-6.219-8.56"],
    [IconName.Send]: ["M10.03 15.76a3 3 0 0 0-1.8-1.8l-5.71-2.08a1 1 0 0 1 .1-1.8l17-7a1 1 0 0 1 1.3 1.3l-7 17a1 1 0 0 1-1.86-.04z", "M20.7 3.3 9.34 14.66"],
    [IconName.Expand]: ["M8 3H5a2 2 0 0 0-2 2v3", "M21 8V5a2 2 0 0 0-2-2h-3", "M3 16v3a2 2 0 0 0 2 2h3", "M16 21h3a2 2 0 0 0 2-2v-3"],
    [IconName.Search]: ["M3 11a8 8 0 1 0 16 0a8 8 0 1 0 -16 0", "m21 21-4.3-4.3"],
    [IconName.Filter]: ["M10 20a1 1 0 0 0 .553.895l2 1A1 1 0 0 0 14 21v-7a2 2 0 0 1 .517-1.341L21.74 4.67A1 1 0 0 0 21 3H3a1 1 0 0 0-.742 1.67l7.225 7.989A2 2 0 0 1 10 14z"],
    [IconName.Dots]: ["M11 12a1 1 0 1 0 2 0a1 1 0 1 0 -2 0", "M18 12a1 1 0 1 0 2 0a1 1 0 1 0 -2 0", "M4 12a1 1 0 1 0 2 0a1 1 0 1 0 -2 0"],
    [IconName.Menu]: ["M4 6h16", "M4 12h16", "M4 18h16"],
    [IconName.Grip]: ["M8 12a1 1 0 1 0 2 0a1 1 0 1 0 -2 0", "M8 5a1 1 0 1 0 2 0a1 1 0 1 0 -2 0", "M8 19a1 1 0 1 0 2 0a1 1 0 1 0 -2 0", "M14 12a1 1 0 1 0 2 0a1 1 0 1 0 -2 0", "M14 5a1 1 0 1 0 2 0a1 1 0 1 0 -2 0", "M14 19a1 1 0 1 0 2 0a1 1 0 1 0 -2 0"],
    [IconName.Minus]: ["M5 12h14"],
    [IconName.Square]: ["M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1 -2 2h-14a2 2 0 0 1 -2 -2v-14a2 2 0 0 1 2 -2z"],
    [IconName.Indent]: ["M21 5H3", "M15 12H3", "M17 19H3"],
    [IconName.Check]: ["M20 6 9 17l-5-5"],
    [IconName.CheckBold]: ["M20 6 9 17l-5-5"],
    [IconName.CloseBold]: ["M18 6 6 18", "m6 6 12 12"],
    [IconName.WarningBold]: ["m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3", "M12 9v4", "M12 17h.01"],
};

/** Drawn filled as well as stroked: solid shapes and dots. */
const SOLID = new Set([IconName.Play, IconName.Stop, IconName.Dots, IconName.Grip]);

const BOLD = new Set([IconName.CheckBold, IconName.CloseBold, IconName.WarningBold]);

const sizes = {xs: 'size-3', sm: 'size-3.5', md: 'size-4', lg: 'size-5', fill: 'size-full'};

type Props = {
    name: IconName;
    size?: keyof typeof sizes;
    /** Colour, motion and the like, never a size. */
    /** Left out, the icon takes the colour of its text. */
    tone?: TextTone;
    /** At 70%: an icon beside its label, quieter than the words. */
    quiet?: boolean;
    class?: JSX.HTMLAttributes<SVGSVGElement>['class'];
};

/** A soft line icon in the text colour. */
export function Icon(props: Props) {
    return (
        <svg
            class={['flex-none', sizes[props.size ?? 'md'], props.tone ? textLook(undefined, props.tone) : '', {'opacity-70': props.quiet}, props.class]}
            viewBox="0 0 24 24"
            fill={SOLID.has(props.name) ? 'currentColor' : 'none'}
            stroke="currentColor"
            stroke-width={BOLD.has(props.name) ? 2.25 : 1.5}
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
        >
            <For each={SHAPES[props.name]}>{(d) => <path d={d}/>}</For>
        </svg>
    );
}
