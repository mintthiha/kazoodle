/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** Override the WebSocket URL of the session server. The account endpoints are
   * found on the same host; see net/serverUrl.ts. */
  readonly VITE_WS_URL?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
