import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  test: {
    environment: "jsdom",
    setupFiles: ["src/test/setup.ts"],
    include: ["src/**/*.test.{ts,tsx}"],
    // The contrast test reads the stylesheets.
    css: true,
    // A form filled in key by key takes seconds on a busy machine.
    testTimeout: 30_000,
  },
});
