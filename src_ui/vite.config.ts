// Vite+ configuration. Nuxt stays the application framework and keeps its own
// framework config in `nuxt.config.ts`; this file only holds the Vite+ toolchain
// settings (formatting, linting and staged-file checks) and is not read by Nuxt.
import { defineConfig } from "vite-plus";

export default defineConfig({
  staged: {
    "*": "vp check --fix",
  },
  fmt: {
    // Generated / framework output is not hand-formatted.
    ignorePatterns: [
      ".nuxt/**",
      ".output/**",
      ".data/**",
      ".nitro/**",
      "gen/**",
      "dist/**",
      ".mcp.json",
    ],
  },
  lint: {
    ignorePatterns: [
      ".nuxt/**",
      ".output/**",
      ".data/**",
      ".nitro/**",
      "gen/**",
      "dist/**",
      ".mcp.json",
    ],
    jsPlugins: [{ name: "vite-plus", specifier: "vite-plus/oxlint-plugin" }],
    rules: { "vite-plus/prefer-vite-plus-imports": "error" },
    options: { typeAware: true, typeCheck: true },
  },
});
