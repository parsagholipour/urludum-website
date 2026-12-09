import { reactRouter } from "@react-router/dev/vite";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [reactRouter()],
  build: {
    // Keep every asset a file (hashed, cached for a year); data: URIs would
    // need a looser Content-Security-Policy.
    assetsInlineLimit: 0,
  },
  server: {
    // `npm run dev` with the contact API running locally (contact/, :8081).
    proxy: { "/api": "http://127.0.0.1:8081" },
  },
});
