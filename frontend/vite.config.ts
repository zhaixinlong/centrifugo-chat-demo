import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";

export default defineConfig({
  plugins: [vue()],
  server: {
    host: "0.0.0.0", // 容器内监听全部 IP
    port: 5173,      // 显式指定端口
    strictPort: true // 避免端口被占用时自动换
  }
});
