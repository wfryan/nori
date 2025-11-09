import tailwindcss from "@tailwindcss/vite";

// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
    ssr: false,
    compatibilityDate: "2025-07-15",
    devtools: { enabled: true },
    modules: ["@nuxt/eslint", "@nuxt/icon"],
    css: ["@/assets/css/main.css"],
    vite: {
        plugins: [tailwindcss()],
    },
    nitro: {
        devProxy: {
            "/api/v1": {
                target: `http://127.0.0.1:3001/api/v1`,
                changeOrigin: true,
                prependPath: true,
            },
        },
    },
    app: {
        head: {
            link: [
                { rel: "preconnect", href: "https://fonts.googleapis.com" },
                {
                    rel: "preconnect",
                    href: "https://fonts.gstatic.com",
                    crossorigin: "",
                },
                {
                    rel: "stylesheet",
                    href: "https://fonts.googleapis.com/css2?family=Inter:ital,opsz,wght@0,14..32,100..900;1,14..32,100..900&display=block",
                },
            ],
        },
    },
});
