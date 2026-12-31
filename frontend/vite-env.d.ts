/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** Base URL of the Copa.Guru backend API (default http://localhost:3000). */
  readonly VITE_API_URL?: string;
  /** OAuth client ID used by the Google login (empty disables the login). */
  readonly VITE_GOOGLE_CLIENT_ID?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
