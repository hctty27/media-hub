# Media Hub frontend

Vue 3 + TypeScript + Vite frontend.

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

## Production integration

The public pages (home, videos, photos, search and resource detail) now use Vue and the existing public API. The admin page now uses Vue for login, Drive authorization, resource editing, sync and performance. Go serves the compiled Vue app for the public and admin routes. Missing API or asset URLs return 404, and content-hashed assets are cached for one year. Direct Go builds require frontend/dist to be copied into internal/app/web/dist first. For local HTTP login, use a development Go configuration with COOKIE_SECURE=false; never change the production setting.
