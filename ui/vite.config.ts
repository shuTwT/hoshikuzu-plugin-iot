import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
import { fileURLToPath } from "node:url";
import Components from "unplugin-vue-components/vite";
import { NaiveUiResolver } from "unplugin-vue-components/resolvers";
import AutoImport from "unplugin-auto-import/vite";

const OUT_DIR_PROD = "../cmd/plugin/assets/console";

const NAME = "iot";

export default defineConfig({
  plugins: [
    vue(),
    Components({
      resolvers: [NaiveUiResolver()],
    }),
    AutoImport({
      imports: [
        "vue",
        {
          "naive-ui": [
            "useDialog",
            "useMessage",
            "useNotification",
            "useLoadingBar",
            "useThemeVars",
          ],
        },
      ],
      dts: true,
    }),
  ],
  build: {
    outDir: OUT_DIR_PROD,
    emptyOutDir: false,
    lib: {
      entry: "src/main.ts",
      name: NAME,
      formats: ["iife"],
      fileName: () => "bundle.js",
      cssFileName: "style",
    },
    rollupOptions: {
      external: ["vue", "vue-router", "pinia"],
      output: {
        globals: {
          vue: "Vue",
          "vue-router": "VueRouter",
          pinia: "Pinia",
        },
      },
    },
  },
  resolve: {
    alias: {
      "@": fileURLToPath(new URL("./src", import.meta.url)),
    },
  },
});
