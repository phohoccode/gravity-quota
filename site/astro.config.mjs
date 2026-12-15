import { defineConfig } from "astro/config";
import tailwindcss from "@tailwindcss/vite";
import sitemap from "@astrojs/sitemap";

const siteUrl =
  process.env.SITE_URL ||
  process.env.CF_PAGES_URL ||
  "https://gravity-quota.pages.dev";

export default defineConfig({
  site: siteUrl,
  output: "static",
  trailingSlash: "ignore",
  i18n: {
    defaultLocale: "en",
    locales: ["en", "vi"],
    routing: {
      prefixDefaultLocale: false,
    },
  },
  integrations: [
    sitemap({
      i18n: {
        defaultLocale: "en",
        locales: {
          en: "en-US",
          vi: "vi-VN",
        },
      },
    }),
  ],
  vite: {
    plugins: [tailwindcss()],
  },
});
