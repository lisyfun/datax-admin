/// <reference types="vite/client" />

declare module '*.vue' {
  import type { DefineComponent } from 'vue';
  // eslint-disable-next-line @typescript-eslint/no-explicit-any, @typescript-eslint/ban-types
  const component: DefineComponent<{}, {}, any>;
  export default component;
}

interface ImportMetaEnv {
  readonly VITE_APP_TITLE: string;
  readonly VITE_API_BASE_URL: string;
  // 应用层请求加密开关。默认关闭。
  // 注意：前端内置的对称密钥会随构建产物下发给所有访问者，
  // 该功能不提供机密性，传输机密性必须依赖 HTTPS。
  readonly VITE_ENABLE_ENCRYPTION?: string;
  readonly VITE_CRYPTO_SECRET_KEY?: string;
  // 允许通过 /external-iframe 嵌入的来源白名单（逗号分隔，如 "https://wiki.example.com"）。
  // 默认空列表 = 禁止嵌入任何外部页面。
  readonly VITE_IFRAME_ALLOWED_ORIGINS?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
