import basicSsl from "@vitejs/plugin-basic-ssl";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

export default defineConfig(({ mode }) => {
	// VITE_BACKEND_ORIGIN is the internal HTTP backend (e.g. http://54.82.134.97:3000)
	const backendOrigin =
		process.env.VITE_BACKEND_ORIGIN || "http://localhost:3000";

	return {
		plugins: [react(), basicSsl()],
		server: {
			host: "0.0.0.0",
			port: 5174,
			https: true,
			proxy: {
				"/api": {
					target: backendOrigin,
					changeOrigin: true,
					secure: false,
				},
			},
		},
		preview: {
			host: "0.0.0.0",
			port: 5174,
			https: true,
			proxy: {
				"/api": {
					target: backendOrigin,
					changeOrigin: true,
					secure: false,
				},
			},
		},
	};
});
