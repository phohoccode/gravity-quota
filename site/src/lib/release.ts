import fallbackData from "../data/release-fallback.json";

export interface ReleaseInfo {
  version: string;
  tag: string;
  publishedAt: string;
  releaseUrl: string;
  zipName: string;
  zipUrl: string;
  zipSizeLabel: string | null;
  exeName: string;
  exeUrl: string;
  exeSizeLabel: string | null;
  checksumsUrl: string;
  checksumsText: string | null;
  highlightsEn: string[];
  highlightsVi: string[];
  source: "github-api" | "fallback";
}

interface GitHubAsset {
  name: string;
  size: number;
  browser_download_url: string;
}

interface GitHubReleaseResponse {
  tag_name?: string;
  published_at?: string;
  html_url?: string;
  assets?: GitHubAsset[];
}

function formatBytes(bytes: number | undefined): string | null {
  if (!bytes || bytes <= 0) return null;
  const mb = bytes / (1024 * 1024);
  if (mb >= 1) return `${mb.toFixed(1)} MB`;
  const kb = bytes / 1024;
  return `${Math.round(kb)} KB`;
}

let cachedRelease: Promise<ReleaseInfo> | null = null;

export function getLatestRelease(): Promise<ReleaseInfo> {
  if (!cachedRelease) {
    cachedRelease = fetchLatestRelease();
  }
  return cachedRelease;
}

async function fetchLatestRelease(): Promise<ReleaseInfo> {
  const fallback: ReleaseInfo = {
    ...fallbackData,
    source: "fallback",
  };

  if (process.env.SKIP_GITHUB_RELEASE_FETCH === "1") {
    return fallback;
  }

  const repo = "phohoccode/gravity-quota";
  const endpoint = `https://api.github.com/repos/${repo}/releases/latest`;
  const headers: Record<string, string> = {
    Accept: "application/vnd.github+json",
    "User-Agent": "gravity-quota-site-build",
  };
  if (process.env.GITHUB_TOKEN) {
    headers.Authorization = `Bearer ${process.env.GITHUB_TOKEN}`;
  }

  try {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), 5000);
    const res = await fetch(endpoint, { headers, signal: controller.signal });
    clearTimeout(timer);

    if (!res.ok) {
      return fallback;
    }

    const data = (await res.json()) as GitHubReleaseResponse;
    const tag = data.tag_name?.trim();
    if (!tag) return fallback;

    const version = tag.replace(/^v/, "");
    const assets = data.assets ?? [];
    const zipAsset = assets.find((a) => a.name.endsWith(".zip"));
    const exeAsset = assets.find((a) => a.name === "gq.exe");
    const sumsAsset = assets.find((a) => a.name === "SHA256SUMS.txt");

    let checksumsText: string | null = null;
    if (sumsAsset?.browser_download_url) {
      try {
        const sumController = new AbortController();
        const sumTimer = setTimeout(() => sumController.abort(), 4000);
        const sumRes = await fetch(sumsAsset.browser_download_url, {
          headers: { "User-Agent": "gravity-quota-site-build" },
          signal: sumController.signal,
        });
        clearTimeout(sumTimer);
        if (sumRes.ok) {
          checksumsText = (await sumRes.text()).trim() || null;
        }
      } catch {
        checksumsText = null;
      }
    }

    const publishedAt = data.published_at
      ? data.published_at.slice(0, 10)
      : fallback.publishedAt;

    return {
      version,
      tag,
      publishedAt,
      releaseUrl: data.html_url || fallback.releaseUrl,
      zipName: zipAsset?.name || `GravityQuota-${tag}-windows-amd64.zip`,
      zipUrl:
        zipAsset?.browser_download_url ||
        `https://github.com/${repo}/releases/download/${tag}/GravityQuota-${tag}-windows-amd64.zip`,
      zipSizeLabel: formatBytes(zipAsset?.size),
      exeName: exeAsset?.name || "gq.exe",
      exeUrl:
        exeAsset?.browser_download_url ||
        `https://github.com/${repo}/releases/download/${tag}/gq.exe`,
      exeSizeLabel: formatBytes(exeAsset?.size),
      checksumsUrl:
        sumsAsset?.browser_download_url ||
        `https://github.com/${repo}/releases/download/${tag}/SHA256SUMS.txt`,
      checksumsText,
      highlightsEn: fallback.highlightsEn,
      highlightsVi: fallback.highlightsVi,
      source: "github-api",
    };
  } catch {
    return fallback;
  }
}
