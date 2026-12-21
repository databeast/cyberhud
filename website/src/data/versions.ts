export interface VersionEntry {
    version: string;
    date: string;
    summary: string;
}

/*
 * Version history shown on the public marketing site.
 * Add newest entries to the top of the list.
 */
export const versionHistory: VersionEntry[] = [
    {
        version: "1.0",
        date: "December 2026",
        summary: "Wayland support, plus a final cleanup of documentation and code cruft for the 1.0 release.",
    },
    {
        version: "0.8",
        date: "December 2026",
        summary: "Core code complete, screeneffects engine implemented, celebrating with a ridiculous number of new thematic attract modes",
    },
    {
        version: "0.2.1",
        date: "November 2026",
        summary: "Adds additional display modes and display panel profiles.",
    },
    {
        version: "0.1.0",
        date: "August 2026",
        summary: "First public release of CyberHUD.",
    },
];
