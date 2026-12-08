export interface SiteConfig {
    projectName: string;
    tagline: string;
    metaDescription: string;
    /* Plain factual summary for structured data (schema.org description). */
    longDescription: string;
    /* Search terms the project should be findable by (structured data). */
    keywords: string[];
    author: {
        name: string;
        handle: string;
        github: string;
    };
    ogImage: string;
    links: {
        install: string;
        github: string;
        docs: string;
        releases: string;
    };
}

export const siteConfig: SiteConfig = {
    projectName: "CyberHUD",
    tagline: "The coolest\n" +
        "Heads-Up Display system\n" +
        "for Small Screens\n" +
        "and Cyberdecks",
    metaDescription:
        "CyberHUD turns SPI/I2C displays from Adafruit, Waveshare, Elecrow and more into working screens with no code — dashboards, monitors, and more on Linux GPIO.",
    longDescription:
        "CyberHUD is an open-source Linux daemon (cyberhudd) and CLI (cyberhudctl) that drives small SPI and I2C " +
        "displays on Raspberry Pi and other GPIO boards: color LCD and OLED HATs and Bonnets, e-paper, Sharp memory " +
        "LCDs and LED matrices from Waveshare, Adafruit and others. It ships ready-made display modes (system " +
        "dashboards, CPU, thermal, storage, WiFi, GPIO and I2C monitors, clock, QR codes, ticker, pager, serial " +
        "monitor, animated attract-mode screensavers) and is configured with JSON and controlled at runtime over a " +
        "Unix socket, with no Python or per-panel driver code.",
    keywords: [
        "Raspberry Pi display",
        "SPI display",
        "I2C display",
        "LCD HAT",
        "OLED HAT",
        "e-paper display",
        "cyberdeck",
        "heads-up display",
        "system monitor display",
        "Waveshare",
        "Adafruit",
        "ST7789",
        "SSD1306",
        "Linux display daemon",
    ],
    author: {
        name: "Conrad Constantine",
        handle: "databeast",
        github: "https://github.com/databeast",
    },
    ogImage: "/images/og-preview.png?v=2",
    links: {
        install: "https://databeast.github.io/cyberhud/getting-started/setup/",
        github: "https://github.com/databeast/cyberhud",
        docs: "https://databeast.github.io/cyberhud",
        releases: "https://github.com/databeast/cyberhud/releases",
    },
};
