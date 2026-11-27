import { readFileSync } from "node:fs";

const siteBrand = process.env.NUXT_PUBLIC_SITE_BRAND || "月离导航";
const categoryTablerIcons = (
  JSON.parse(
    readFileSync(
      new URL(
        "../api/contracts/iconcontract/category-tabler.v1.json",
        import.meta.url,
      ),
      "utf8",
    ),
  ) as { icons: string[] }
).icons;
const cookieSecure =
  process.env.NUXT_COOKIE_SECURE === undefined
    ? process.env.NODE_ENV === "production"
    : process.env.NUXT_COOKIE_SECURE === "true";

export default defineNuxtConfig({
  extends: ["@yueli/identity-nuxt"],
  modules: [["@yueli/traffic-nuxt", {
    origin: "https://nav.yuelili.com",
    pageViews: false,
    routes: [{ pattern: "^/(?:navigation|(?:categories|topics)/[^/]+)?$", resource: "/" }],
  }],"@nuxt/ui", "@yueli/ui", "@yueli/nuxt-runtime"],
  vite: {
    resolve: {
      dedupe: ["vue", "vue-router", "@vue/runtime-core", "@vue/runtime-dom"],
    },
    optimizeDeps: {
      include: ["zod"],
    },
  },
  icon: {
    provider: "none",
    fallbackToApi: false,
    serverBundle: { collections: ["tabler"] },
    clientBundle: {
      icons: [
        "tabler:grid-dots",
        ...categoryTablerIcons.map((icon) => icon.replace(/^i-tabler-/, "tabler:")),
      ],
      scan: {
        globInclude: [
          "app/**/*.{vue,js,mjs,ts,jsx,tsx}",
          "node_modules/@yueli/**/*.{vue,js,mjs,ts,jsx,tsx}",
        ],
        globExclude: [
          "test/**",
          "tests/**",
          "coverage/**",
          "dist/**",
          ".nuxt/**",
          ".output/**",
          ".*",
        ],
      },
      sizeLimitKb: 256,
    },
  },
  yueliRuntime: {
    defaultTarget: "platform",
    targets: {
      platform: {
        path: "/",
        ssr: {
          cookies: [],
          headers: ["accept-language", "user-agent"],
        },
      },
      identity: {
        path: "/identity-api",
        ssr: {
          cookies: [],
          headers: ["accept-language", "user-agent"],
        },
      },
    },
  },
  css: ["~/assets/css/main.css"],
  routeRules: {
    "/": { ssr: false },
    "/api/v1/site/branding": {
      headers: { "access-control-allow-origin": "*" },
    },
  },
  colorMode: { preference: "dark", fallback: "dark" },
  app: {
    head: {
      link: [
        { rel: "apple-touch-icon", sizes: "180x180", href: "/apple-touch-icon.png?v=20260929" },
      ],
      htmlAttrs: { lang: "zh-CN" },
      meta: [
        { property: "og:site_name", content: siteBrand },
        { property: "og:type", content: "website" },
        { name: "twitter:card", content: "summary" },
      ],
    },
  },
  fonts: {
    providers: {
      google: false,
      googleicons: false,
      bunny: false,
      fontshare: false,
      fontsource: false,
    },
  },
  nitro: {
    esbuild: {
      options: {
        exclude: /node_modules(?!.*(?:@yueli\+|@yueli[\\/]))/,
      },
    },
  },
  buildDir: process.env.NUXT_BUILD_DIR || ".nuxt",
  devServer: {
    host: "127.0.0.1",
    port: Number(process.env.NUXT_DEV_PORT || "3006"),
  },
  runtimeConfig: {
    apiBase: process.env.NUXT_API_BASE || "http://127.0.0.1:8090",
    downstreamBase: process.env.NUXT_DOWNSTREAM_BASE || "http://127.0.0.1:8090",
    identityBase:
      process.env.NUXT_IDENTITY_BASE || "http://127.0.0.1:8081",
    cookieSecure,
    authCookieSecure: cookieSecure,
    guestCookieSecure: cookieSecure,
    guestSessionTtlSeconds: 30 * 24 * 60 * 60,
    sealSecret:
      process.env.NUXT_SEAL_SECRET ||
      "dev-nav-seal-secret-change-me-0123456789abcdef",
    public: {
      oidcIssuer:
        process.env.NUXT_PUBLIC_OIDC_ISSUER || "http://localhost:8081",
      oidcClientId: process.env.NUXT_PUBLIC_OIDC_CLIENT_ID || "nav-yueli-web",
      oidcRedirectUri:
        process.env.NUXT_PUBLIC_OIDC_REDIRECT_URI ||
        "http://localhost:3006/auth/callback",
      oidcPostLogoutRedirectUri:
        process.env.NUXT_PUBLIC_OIDC_POST_LOGOUT_REDIRECT_URI ||
        "http://localhost:3006/",
      oidcScopes:
        process.env.NUXT_PUBLIC_OIDC_SCOPES ||
        "openid profile email roles offline_access",
      accountUrl:
        process.env.NUXT_PUBLIC_ACCOUNT_URL || "http://localhost:3000",
      siteSlug: process.env.NUXT_PUBLIC_SITE_SLUG || "nav-yueli",
      siteBrand,
      siteDomain: process.env.NUXT_PUBLIC_SITE_DOMAIN || "nav.localhost",
    },
  },
  devtools: { enabled: true },
});
