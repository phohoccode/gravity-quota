export type Locale = "en" | "vi";

export interface ScreenItem {
  id: string;
  tabLabel: string;
  title: string;
  caption: string;
  image: string;
  width: number;
  height: number;
  alt: string;
}

export interface CapabilityItem {
  number: string;
  icon: "users" | "monitor" | "refresh" | "bell" | "chart" | "terminal" | "clock";
  title: string;
  description: string;
  condition: string;
  actionLabel: string;
  actionTarget: string;
}

export interface UseCaseItem {
  icon: "briefcase" | "code" | "clock" | "layers";
  context: string;
  title: string;
  benefit: string;
  note: string;
}

export interface MetricItem {
  value: string;
  unit: string;
  label: string;
  note: string;
}

export interface FreshnessStateItem {
  state: string;
  tone: "emerald" | "accent" | "amber" | "muted";
  customerMeaning: string;
}

export interface PrivacyItem {
  title: string;
  description: string;
}

export interface DocLinkItem {
  label: string;
  href: string;
}

export interface StepItem {
  number: string;
  title: string;
  description: string;
}

export interface FaqItem {
  question: string;
  answer: string;
}

export interface CliSnippet {
  label: string;
  command: string;
  summary: string;
}

export interface SiteContent {
  lang: Locale;
  meta: {
    title: string;
    description: string;
    skipToContent: string;
  };
  nav: {
    brand: string;
    links: { label: string; href: string }[];
    langSwitchLabel: string;
    langSwitchHref: string;
    themeToggleLabel: string;
    ctaLabel: string;
    ctaHref: string;
  };
  hero: {
    eyebrow: string;
    titleLine1: string;
    titleLine2: string;
    description: string;
    primaryCta: string;
    secondaryCta: string;
    devPromptLabel: string;
    devCliLinkLabel: string;
    devDocsLinkLabel: string;
    devDocsLinkHref: string;
  };
  capabilities: {
    eyebrow: string;
    title: string;
    description: string;
    items: CapabilityItem[];
  };
  gallery: {
    eyebrow: string;
    title: string;
    description: string;
    zoomLabel: string;
    cliTabLabel: string;
    cliEyebrow: string;
    cliTitle: string;
    cliDescription: string;
    cliTuiSummary: string;
    cliDocsLinkLabel: string;
    cliDocsLinkHref: string;
    copyLabel: string;
    copiedLabel: string;
    screens: ScreenItem[];
    cliSnippets: CliSnippet[];
  };
  useCases: {
    eyebrow: string;
    title: string;
    description: string;
    items: UseCaseItem[];
  };
  trust: {
    eyebrow: string;
    title: string;
    description: string;
    metrics: MetricItem[];
    benchmarkNote: string;
    benchmarkLinkLabel: string;
    benchmarkLinkHref: string;
    freshnessTitle: string;
    freshnessDescription: string;
    freshnessStates: FreshnessStateItem[];
    privacyItems: PrivacyItem[];
    deepDiveSummary: string;
    deepDiveColumns: string[];
    deepDiveRows: string[][];
    deepDiveBoundary: string;
    devDocsTitle: string;
    devDocsLinks: DocLinkItem[];
  };
  gettingStarted: {
    eyebrow: string;
    title: string;
    description: string;
    steps: StepItem[];
    requirementsTitle: string;
    requirementsList: string[];
    modalButtonLabel: string;
    modalTitle: string;
    modalCloseLabel: string;
    modalShortcutsTitle: string;
    modalShortcuts: { key: string; action: string }[];
    modalLimitsTitle: string;
    modalLimits: string[];
  };
  faq: {
    eyebrow: string;
    title: string;
    description: string;
    docsLinkLabel: string;
    docsLinkHref: string;
    items: FaqItem[];
  };
  download: {
    eyebrow: string;
    title: string;
    description: string;
    recommendedBadge: string;
    zipTitle: string;
    zipDesc: string;
    zipMetaPrefix: string;
    zipCmdLabel: string;
    zipCmd: string;
    zipButton: string;
    exeTitle: string;
    exeDesc: string;
    exeMetaPrefix: string;
    exeNote: string;
    exeButton: string;
    sourceTitle: string;
    sourceDesc: string;
    sourceMeta: string;
    sourceCmd: string;
    sourceButton: string;
    smartScreenTitle: string;
    smartScreenBody: string;
    checksumTitle: string;
    checksumCommand: string;
    checksumLinkLabel: string;
    releaseNotesSummary: string;
    allReleasesLabel: string;
  };
  finalCta: {
    title: string;
    description: string;
    primaryCta: string;
    secondaryCta: string;
  };
  footer: {
    tagline: string;
    links: { label: string; href: string }[];
    copyright: string;
    disclaimer: string;
  };
}
