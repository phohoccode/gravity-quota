import type { SiteContent } from "./types";

export const enContent: SiteContent = {
  lang: "en",
  meta: {
    title: "GravityQuota — Monitor Google Antigravity Quotas on Windows",
    description:
      "Track remaining Google Antigravity quotas, recovery timers, desktop alerts, and usage history across multiple accounts on Windows.",
    skipToContent: "Skip to main content",
  },
  nav: {
    brand: "GravityQuota",
    links: [
      { label: "Features", href: "#capabilities" },
      { label: "Screens", href: "#gallery" },
      { label: "Use Cases", href: "#use-cases" },
      { label: "Privacy", href: "#trust" },
      { label: "FAQ", href: "#faq" },
    ],
    langSwitchLabel: "VI",
    langSwitchHref: "/vi/",
    themeToggleLabel: "Toggle dark or light theme",
    ctaLabel: "Download",
    ctaHref: "#download",
  },
  hero: {
    eyebrow: "Windows x64 · Open Source · Local Utility",
    titleLine1: "Know your AI limits.",
    titleLine2: "Stay ahead of every session.",
    description:
      "Monitor your Google Antigravity quotas, manage multiple accounts in one place, and see exactly when each AI limit resets so your work never hits an unexpected wall.",
    primaryCta: "Download GravityQuota",
    secondaryCta: "See how it works",
    devPromptLabel: "For developers:",
    devCliLinkLabel: "CLI & JSON Output",
    devDocsLinkLabel: "Documentation",
    devDocsLinkHref: "https://github.com/phohoccode/gravity-quota#readme",
  },
  capabilities: {
    eyebrow: "Capabilities",
    title: "Every quota detail, in one place.",
    description:
      "Built for clarity at a glance, with optional developer tools when you want deeper control.",
    items: [
      {
        number: "01",
        icon: "monitor",
        title: "Track AI model limits",
        description:
          "See remaining quota bars for each AI model group reported by your Antigravity session in one clear view.",
        condition: "Shows groups reported by your session",
        actionLabel: "See screens",
        actionTarget: "#gallery",
      },
      {
        number: "02",
        icon: "users",
        title: "Monitor multiple accounts",
        description:
          "Keep personal and work Google Antigravity accounts organized separately on your Windows PC without signing out.",
        condition: "Requires local NTFS drive on Windows",
        actionLabel: "See privacy",
        actionTarget: "#trust",
      },
      {
        number: "03",
        icon: "clock",
        title: "Know recovery times",
        description:
          "Check exact reset dates and live countdown timers so you know when AI capacity becomes available again.",
        condition: "Displays provider-reported reset times",
        actionLabel: "See dashboard",
        actionTarget: "#gallery",
      },
      {
        number: "04",
        icon: "refresh",
        title: "Refresh on your terms",
        description:
          "Let GravityQuota check periodically on an adaptive schedule or trigger a manual refresh whenever you need fresh numbers.",
        condition: "Adaptive, Fixed Interval, or Manual modes",
        actionLabel: "See states",
        actionTarget: "#trust",
      },
      {
        number: "05",
        icon: "chart",
        title: "Review usage history",
        description:
          "Observe how your quota changes from 1 hour to 90 days, compare accounts, and estimate remaining runway.",
        condition: "Stored locally; estimates are not guarantees",
        actionLabel: "See charts",
        actionTarget: "#gallery",
      },
      {
        number: "06",
        icon: "bell",
        title: "Alerts & scriptable CLI",
        description:
          "Minimize to the Windows tray for low-quota alerts, or query structured JSON status inside your own scripts.",
        condition: "Optional PATH installer & CLI commands",
        actionLabel: "See CLI mode",
        actionTarget: "#gallery-cli",
      },
    ],
  },
  gallery: {
    eyebrow: "Product Showcase",
    title: "See quotas visually before you install",
    description:
      "Unedited captures from GravityQuota v0.5.0 using illustrative demo data to show how limits, resets, alerts, and charts appear.",
    zoomLabel: "Zoom image",
    cliTabLabel: "CLI & Developer Mode",
    cliEyebrow: "Developer Experience",
    cliTitle: "Monitor quotas directly in your development workflow",
    cliDescription:
      "Use the interactive terminal UI (TUI) for live keyboard navigation or call verified gq commands from PowerShell and automation scripts.",
    cliTuiSummary:
      "Interactive TUI shortcuts: / filter accounts · O multi-account overview · F4 history & analytics · M actions · S settings · T system tray.",
    cliDocsLinkLabel: "Read full CLI reference on GitHub",
    cliDocsLinkHref: "https://github.com/phohoccode/gravity-quota#5-c%C3%A1c-l%E1%BB%87nh-cli-ph%E1%BB%95-bi%E1%BA%BFn",
    copyLabel: "Copy",
    copiedLabel: "Copied",
    screens: [
      {
        id: "gal-dashboard",
        tabLabel: "Dashboard",
        title: "Main Quota Dashboard (Demo Data)",
        caption:
          "Compare accounts side by side with remaining quota bars by model group, exact reset timestamps, and update status.",
        image: "/images/dashboard-windows-terminal.png",
        width: 1119,
        height: 632,
        alt: "GravityQuota main dashboard inside Windows Terminal showing illustrative account quotas, model groups, and reset timers",
      },
      {
        id: "gal-tray",
        tabLabel: "Tray & Alerts",
        title: "Windows System Tray & Alerts (Demo Data)",
        caption:
          "Color-coded GQ tray icon (green, amber, red, gray) plus desktop notifications that point out your fullest backup account.",
        image: "/images/tray-and-alerts.png",
        width: 1120,
        height: 520,
        alt: "GravityQuota Windows System Tray icon states, Focus account menu, and Toast notification",
      },
      {
        id: "gal-analytics",
        tabLabel: "Analytics (F4)",
        title: "Usage History & Reset Charts (Demo Data)",
        caption:
          "Track percentage-point changes over 1h–90d, inspect reset markers (R), and view estimated runway from local observations.",
        image: "/images/analytics-windows-terminal.png",
        width: 1119,
        height: 632,
        alt: "GravityQuota F4 Analytics chart inside Windows Terminal with reset markers and depletion estimate",
      },
      {
        id: "gal-actions",
        tabLabel: "Actions (M)",
        title: "Quick Actions Menu (Demo Data)",
        caption:
          "Press M to refresh all accounts, search profiles, add or sign in to an account, rename, or remove safely.",
        image: "/images/actions-windows-terminal.png",
        width: 1119,
        height: 632,
        alt: "GravityQuota M Actions popup menu inside Windows Terminal",
      },
      {
        id: "gal-settings",
        tabLabel: "Settings (S)",
        title: "Refresh, History & Alert Settings (Demo Data)",
        caption:
          "Press S to configure Adaptive or Fixed refresh intervals, local history retention, and Windows desktop alert thresholds.",
        image: "/images/settings-windows-terminal.png",
        width: 1119,
        height: 632,
        alt: "GravityQuota S Settings view inside Windows Terminal",
      },
    ],
    cliSnippets: [
      {
        label: "Query all accounts as JSON",
        command: "gq quota --json",
        summary: "Returns cached or fresh quota snapshots, status, and reset timestamps on stdout.",
      },
      {
        label: "Force a fresh live check",
        command: "gq refresh work",
        summary: "Requests an immediate live quota update for the selected profile.",
      },
      {
        label: "Inspect local consumption analytics",
        command: "gq analytics work --range 24h --json",
        summary: "Analyzes observed percentage-point changes and reset events from local SQLite history.",
      },
      {
        label: "Export 7-day local history to CSV",
        command: "gq history export work --range 7d --format csv --out work-history.csv",
        summary: "Writes an atomic CSV export inside the private exports folder without network calls.",
      },
      {
        label: "Run silently in the Windows System Tray",
        command: "gq tray -d --account work",
        summary: "Starts the background tray monitor pinned to your chosen profile with Toast alerts.",
      },
      {
        label: "Verify CLI, folders, and session health",
        command: "gq doctor",
        summary: "Checks official agy availability, Windows NTFS directory permissions, and saved sessions.",
      },
    ],
  },
  useCases: {
    eyebrow: "Everyday Use Cases",
    title: "Built for how you actually work with AI",
    description:
      "Practical ways to stay informed and plan ahead — without changing provider rules or interrupting your flow.",
    items: [
      {
        icon: "code",
        context: "AI-Assisted Coding",
        title: "Check remaining room while coding",
        benefit:
          "Keep an eye on your active account from the Windows tray or terminal without opening extra browser tabs.",
        note: "Alerts trigger once per reset cycle to avoid distractions.",
      },
      {
        icon: "briefcase",
        context: "Multiple Accounts",
        title: "Stop checking accounts one by one",
        benefit:
          "See personal and team Antigravity accounts together so you know which authorized account is ready when needed.",
        note: "Each profile stays cleanly isolated; GravityQuota never switches IDE logins automatically.",
      },
      {
        icon: "clock",
        context: "Long Development Sessions",
        title: "Plan big tasks before hitting zero",
        benefit:
          "Review reset countdowns and recent consumption trends before starting a long refactor or debugging sprint.",
        note: "Helps avoid mid-task interruptions by planning around reset windows.",
      },
      {
        icon: "layers",
        context: "Model Selection & Planning",
        title: "Pick the right AI model group for the job",
        benefit:
          "Check which model groups still have healthy capacity so you can pace heavy workloads across the day.",
        note: "Displays the exact groups and percentages reported by Antigravity.",
      },
    ],
  },
  trust: {
    eyebrow: "Performance, Freshness & Privacy",
    title: "Fast to check. Clear about your data.",
    description:
      "Local-first Windows architecture with transparent data states, honest benchmarks, and zero external tracking servers.",
    metrics: [
      {
        value: "~20",
        unit: "MB",
        label: "Idle terminal memory",
        note: "Measured working set (19.6–20.9 MB) across 60s idle windows",
      },
      {
        value: "0.76",
        unit: "ms",
        label: "Dashboard frame render",
        note: "Simulated 500-profile stress view at 120×40 terminal size",
      },
      {
        value: "29.5",
        unit: "ms",
        label: "Median CLI startup",
        note: "Measured over 30 runs of gq version on Windows 11",
      },
      {
        value: "0",
        unit: "telemetry",
        label: "External tracking servers",
        note: "No usage telemetry, cloud sync, or third-party analytics endpoints",
      },
    ],
    benchmarkNote:
      "Benchmarks were recorded on Windows 11 (Intel Core i5-11400H, Go 1.27.5) using local mock/idle harnesses. Actual responsiveness and refresh speed depend on your PC and Antigravity CLI.",
    benchmarkLinkLabel: "Read full performance report on GitHub",
    benchmarkLinkHref:
      "https://github.com/phohoccode/gravity-quota/blob/main/docs/audit/PERFORMANCE_REPORT.md",
    freshnessTitle: "How update statuses stay honest",
    freshnessDescription:
      "GravityQuota refreshes on a schedule or when you ask — never claiming real-time streaming when showing saved data.",
    freshnessStates: [
      {
        state: "Live",
        tone: "emerald",
        customerMeaning: "Fresh numbers retrieved directly from Antigravity on the latest check.",
      },
      {
        state: "Cached",
        tone: "accent",
        customerMeaning: "Recent saved snapshot reused within the cache window to avoid extra requests.",
      },
      {
        state: "Stale",
        tone: "amber",
        customerMeaning: "Older saved snapshot shown because a newer refresh failed or is waiting to retry.",
      },
      {
        state: "Unavailable",
        tone: "muted",
        customerMeaning: "No snapshot yet, or the account needs a fresh Google sign-in.",
      },
    ],
    privacyItems: [
      {
        title: "Browser sign-in, no password sharing",
        description:
          "Sign-in happens in your browser through Google's official Antigravity CLI (agy). GravityQuota never asks for your Google password.",
      },
      {
        title: "Local Windows storage, read-only queries",
        description:
          "Reads only quota groups, percentages, and reset times into %LOCALAPPDATA%\\GravityQuota. Never sends telemetry or modifies your Google account.",
      },
      {
        title: "Removable anytime",
        description:
          "Remove any connected profile in one step (TUI or gq remove) to delete local session files without touching your actual Google account.",
      },
    ],
    deepDiveSummary: "Developer details: Benchmarks, storage boundaries & security docs",
    deepDiveColumns: ["Measurement", "Observed Result", "Test Scope"],
    deepDiveRows: [
      ["TUI render (1 profile, 120×40)", "0.60 ms / frame", "Synthetic mixed Live/Cached/Stale view"],
      ["TUI render (500 profiles, 120×40)", "0.76 ms / frame", "Synthetic stress benchmark (-benchtime=200ms)"],
      ["Adaptive scheduler (6 profiles / 1h)", "259 mock checks", "30s active / 120s background with jitter"],
      ["History database & exports", "Local SQLite + exports/", "No tokens or emails stored; atomic CSV/JSON export"],
    ],
    deepDiveBoundary:
      "Profile isolation relies on Windows NTFS private directory ACLs and reparse/hardlink checks; it is filesystem isolation, not full-disk encryption against local administrators.",
    devDocsTitle: "Technical & security documentation:",
    devDocsLinks: [
      { label: "Privacy & Isolation", href: "https://github.com/phohoccode/gravity-quota/blob/main/docs/analytics/PRIVACY.md" },
      { label: "Data Retention", href: "https://github.com/phohoccode/gravity-quota/blob/main/docs/analytics/DATA_RETENTION.md" },
      { label: "Security Audit", href: "https://github.com/phohoccode/gravity-quota/blob/main/docs/audit/SECURITY_AUDIT.md" },
      { label: "Threat Model", href: "https://github.com/phohoccode/gravity-quota/blob/main/docs/audit/THREAT_MODEL.md" },
      { label: "Analytics Architecture", href: "https://github.com/phohoccode/gravity-quota/blob/main/docs/analytics/ARCHITECTURE.md" },
    ],
  },
  gettingStarted: {
    eyebrow: "How It Works",
    title: "Start in three simple steps",
    description:
      "Download for Windows, sign in through Google's official Antigravity flow, and monitor everything from one place.",
    steps: [
      {
        number: "01",
        title: "Install GravityQuota",
        description:
          "Download the Windows ZIP (includes install-windows.ps1) or run standalone gq.exe directly.",
      },
      {
        number: "02",
        title: "Connect your account",
        description:
          "If agy isn't installed yet, choose Set up → Install inside the app, then press A to sign in via Google in your browser.",
      },
      {
        number: "03",
        title: "Track quotas & resets",
        description:
          "See remaining limits and recovery countdowns immediately, or press T to keep an eye on status from the Windows tray.",
      },
    ],
    requirementsTitle: "Required to run",
    requirementsList: [
      "Windows 10 or Windows 11 (x64)",
      "Local NTFS drive (needed for isolated profile folders)",
      "Official Google Antigravity CLI (agy — installable on first run)",
    ],
    modalButtonLabel: "View keyboard shortcuts & scope limits",
    modalTitle: "Dashboard Shortcuts & Compatibility Scope",
    modalCloseLabel: "Close",
    modalShortcutsTitle: "Interactive Dashboard Shortcuts",
    modalShortcuts: [
      { key: "R / Shift+R", action: "Refresh selected account / Refresh all accounts" },
      { key: "M", action: "Open Actions menu (Add, Sign in, Rename, Remove, Find)" },
      { key: "A / L / N / D", action: "Direct Add / Re-login / Rename / Remove profile" },
      { key: "O", action: "Switch to multi-account Overview screen" },
      { key: "F4", action: "Open local Usage History & Analytics charts" },
      { key: "T", action: "Minimize to Windows System Tray focused on selected account" },
      { key: "S", action: "Open Settings (Refresh mode, History retention, Toast alerts)" },
      { key: "/ / ? / Q", action: "Filter accounts / Help / Quit" },
    ],
    modalLimitsTitle: "Important Scope & Limitations",
    modalLimits: [
      "Windows x64 only (requires a local NTFS volume; network or FAT32 drives are not supported for profile isolation).",
      "Does not store Google passwords or bypass provider limits — relies on official Antigravity CLI (agy).",
      "Analytics records snapshots only when live refreshes succeed; forecasts are estimates in percentage points, not guarantees.",
    ],
  },
  faq: {
    eyebrow: "FAQ",
    title: "Straight answers for every question",
    description:
      "Clear details about what GravityQuota does, what it doesn't do, and how your accounts stay safe.",
    docsLinkLabel: "Read full documentation on GitHub",
    docsLinkHref: "https://github.com/phohoccode/gravity-quota#readme",
    items: [
      {
        question: "What is GravityQuota?",
        answer:
          "GravityQuota (gq) is an open-source Windows terminal and system tray utility for monitoring remaining AI quotas, reset times, and local usage history across Google Antigravity accounts.",
      },
      {
        question: "Is GravityQuota free?",
        answer:
          "Yes. GravityQuota is free and open source under the MIT License, with no subscriptions, paid tiers, or usage tracking.",
      },
      {
        question: "Which AI models does it support?",
        answer:
          "It automatically displays whatever model groups and quota buckets your active Google Antigravity session reports (for example Gemini or Claude/GPT groups shown in the dashboard).",
      },
      {
        question: "Can I manage multiple accounts?",
        answer:
          "Yes. You can add multiple profiles and track them side by side in one dashboard, with each profile's local session isolated on your Windows NTFS drive.",
      },
      {
        question: "Does it increase my AI quota or auto-switch accounts?",
        answer:
          "No. GravityQuota only monitors and displays the limits reported by Antigravity. It never bypasses quotas and does not automatically switch accounts inside your IDE — it simply helps you plan and can suggest which backup profile has more quota remaining.",
      },
      {
        question: "How do I connect a Google account, and is it safe?",
        answer:
          "Press A (or run gq login) to sign in inside your browser via Google's official Antigravity CLI. GravityQuota never asks for your password, sends no external telemetry, and lets you remove any local profile without affecting your Google account.",
      },
      {
        question: "How does quota update, and why might numbers look outdated?",
        answer:
          "GravityQuota checks on a periodic schedule (Adaptive, Fixed, or Manual) and caches recent snapshots briefly. If a refresh hasn't run or is waiting after a network/rate-limit error, the status clearly marks data as Cached or Stale instead of pretending it's live.",
      },
      {
        question: "Where is my account data stored?",
        answer:
          "All profiles, local caches, and optional SQLite history are stored locally in %LOCALAPPDATA%\\GravityQuota on your Windows PC. History databases never store tokens or email addresses.",
      },
      {
        question: "Which OS is supported, and do I need extra software?",
        answer:
          "Currently Windows 10/11 (x64) on a local NTFS drive is supported (macOS and Linux are not supported). You need the official Antigravity CLI (agy), which GravityQuota can help install on first launch.",
      },
      {
        question: "Why does Windows SmartScreen warn on first launch?",
        answer:
          "The executable is not yet signed with a commercial Authenticode certificate. Always verify the SHA-256 hash against SHA256SUMS.txt on GitHub Releases before choosing More info → Run anyway.",
      },
      {
        question: "Can developers use CLI commands and JSON output?",
        answer:
          "Yes. Run commands like gq quota --json, gq refresh, gq analytics --json, gq history export --format csv, or gq tray -d directly from PowerShell or automation scripts.",
      },
    ],
  },
  download: {
    eyebrow: "Download",
    title: "Get GravityQuota for Windows",
    description:
      "Start with the recommended Windows installer package, or choose portable and source options for developers.",
    recommendedBadge: "Recommended",
    zipTitle: "Windows ZIP + PATH Installer",
    zipDesc:
      "Best for most users and CLI workflows. Includes gq.exe and install-windows.ps1 so you can run gq from any terminal.",
    zipMetaPrefix: "Windows x64",
    zipCmdLabel: "Run after unzipping:",
    zipCmd: ".\\install-windows.ps1",
    zipButton: "Download Windows ZIP",
    exeTitle: "Portable Single File (Optional)",
    exeDesc:
      "Standalone gq.exe with no installation script. Double-click to open the dashboard right away.",
    exeMetaPrefix: "Windows x64 · 1 file",
    exeNote: "Ideal for quick testing or portable utility folders.",
    exeButton: "Download gq.exe",
    sourceTitle: "Build from Source (Developers)",
    sourceDesc:
      "Inspect the Go codebase and compile directly on Windows x64 with Go 1.26+.",
    sourceMeta: "MIT License · Go 1.26+",
    sourceCmd: "go build -o gq.exe ./cmd/gq",
    sourceButton: "View Source on GitHub",
    smartScreenTitle: "Windows SmartScreen notice",
    smartScreenBody:
      "Because gq.exe is currently unsigned, Windows may show \"Windows protected your PC\" on first run. Verify the SHA-256 checksum below first, then select More info → Run anyway.",
    checksumTitle: "Verify file integrity (PowerShell)",
    checksumCommand: "Get-FileHash .\\gq.exe -Algorithm SHA256",
    checksumLinkLabel: "Open SHA256SUMS.txt",
    releaseNotesSummary: "Release highlights & SHA-256 checksums",
    allReleasesLabel: "Browse all releases & docs on GitHub",
  },
  finalCta: {
    title: "Understand every quota before you start",
    description:
      "Download the latest Windows release or explore the open-source repository on GitHub.",
    primaryCta: "Download GravityQuota",
    secondaryCta: "View on GitHub",
  },
  footer: {
    tagline: "Local-first Windows quota monitor for Google Antigravity.",
    links: [
      { label: "Documentation", href: "https://github.com/phohoccode/gravity-quota#readme" },
      { label: "GitHub Repository", href: "https://github.com/phohoccode/gravity-quota" },
      { label: "Releases", href: "https://github.com/phohoccode/gravity-quota/releases" },
      { label: "MIT License", href: "https://github.com/phohoccode/gravity-quota/blob/main/LICENSE" },
      { label: "Privacy Notes", href: "https://github.com/phohoccode/gravity-quota/blob/main/docs/analytics/PRIVACY.md" },
      { label: "Security Audit", href: "https://github.com/phohoccode/gravity-quota/blob/main/docs/audit/SECURITY_AUDIT.md" },
      { label: "Third-Party Notices", href: "https://github.com/phohoccode/gravity-quota/blob/main/THIRD_PARTY_NOTICES.md" },
    ],
    copyright: "Copyright © 2026 phohoccode · Released under the MIT License.",
    disclaimer:
      "Independent open-source project. Not affiliated with, endorsed by, or sponsored by Google.",
  },
};
