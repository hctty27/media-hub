# Media Hub frontend

Vue 3 + TypeScript + Vite frontend foundation.

## Requirements

- Node.js `^22.18.0 || >=24.12.0`
- npm

## Local development

From this directory:

```bash
npm ci
npm run typecheck
npm run dev
```

Vite listens on `http://localhost:5173`. API requests under `/api` are proxied to the existing Go service at `http://127.0.0.1:8080`.

## Production build

```bash
npm run typecheck
npm run build
```

The generated static files are written to `frontend/dist`. The Docker build copies these files into `internal/app/web/dist` before compiling Go, where they are embedded in the application binary.

## Migration boundary

The public pages (home, videos, photos, search and resource detail) now use Vue and the existing public API. Admin remains a placeholder in Vite development. The Go-served legacy frontend still handles all production URLs until the admin migration and full regression verification.
