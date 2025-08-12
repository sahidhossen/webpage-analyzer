// import { defineConfig } from 'vite';
import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
	plugins: [tailwindcss(), react()],
	server: { port: 3000 },
	test: {
		globals: true,
		environment: "jsdom",
		setupFiles: "./src/tests/setupTests.ts",
	},
});
