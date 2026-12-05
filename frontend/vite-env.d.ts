/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** Base URL of the Copa.Guru backend API (default http://localhost:3000). */
  readonly VITE_API_URL?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
