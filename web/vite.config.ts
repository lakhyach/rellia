import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import { fileURLToPath } from "node:url";

// The cockpit talks to the control plane through /api in every environment.
// This dev proxy strips that prefix and sends requests to the local loopback API.
const BACKEND = process.env.RELLIA_API_TARGET || process.env.FATHOM_API_TARGET || "http://127.0.0.1:8080";

export default defineConfig({
  // vitest bundles its own vite copy; the react plugin is typed against the
  // app's vite 8, so the arrays differ structurally. The runtime contract is
  // identical — cast across the two vite type universes at this single seam.
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  plugins: [react(), tailwindcss()] as any,
  resolve: {
    alias: {
      "@": fileURLToPath(new URL("./src", import.meta.url)),
    },
  },
  server: {
    proxy: {
      "/api": {
        target: BACKEND,
        changeOrigin: false,
        rewrite: (path) => path.replace(/^\/api/, ""),
        // A top-level navigation to an API URL should resolve the SPA shell;
        // fetch requests from the app still proxy to the backend.
        bypass(req) {
          if (req.headers.accept?.includes("text/html")) return "/index.html";
          return null;
        },
      },
    },
  },
  test: {
    environment: "jsdom",
    setupFiles: ["./src/test/setup.ts"],
    globals: true,
  },
  build: {
    sourcemap: true,
    target: "es2022",
  },
});
