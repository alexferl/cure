import path from "node:path"

import solid from "@solidjs/vite-plugin"
import tailwindcss from "@tailwindcss/vite"
import wails from "@wailsio/runtime/plugins/vite"

import { defineConfig } from "vitest/config"

export default defineConfig({
  plugins: [solid(), tailwindcss(), wails("./bindings")],

  resolve: {
    alias: [
      // Prefix-only entry so "@" or "@/x" resolves to the frontend root.
      { find: /^@\//, replacement: `${path.resolve(import.meta.dirname, "./")}/` },
    ],
  },

  build: {
    target: "es2023",
    outDir: "dist",
  },

  optimizeDeps: {
    extensions: [".ts", ".tsx"],
  },

  server: {
    // The Wails dev runner proxies the app's asset requests to this server.
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
  },

  test: {
    environment: "jsdom",
    setupFiles: ["./test/setup.js"],
    coverage: {
      provider: "v8",
      reporter: ["text", "json", "html", "lcov"],
      reportsDirectory: "./coverage",
      exclude: ["tests/**", "examples/**", "docs/**", "*.config.js", "**/*.test.js", "coverage/**"],
    },
  },
})
