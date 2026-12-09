import { defineConfig } from "vitest/config";

// Component tests run without the React Router Vite plugin.
export default defineConfig({
  test: {
    environment: "jsdom",
    include: ["app/**/*.test.tsx"],
  },
});
