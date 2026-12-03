# Security Policy

## Reporting a Vulnerability

If you discover a security vulnerability in RepEngine, please **do not open a public GitHub issue** with exploit details.

Instead, report it privately via GitHub Security Advisories or contact the repository maintainer directly.

## Self-Hosting & Production Hardening Checklist

When deploying RepEngine outside localhost (`docker-compose.prod.yml`):

1. **Change all default secrets in `.env`:**
   - Generate a strong `JWT_SECRET` (`openssl rand -hex 32`).
   - Set unique passwords for `POSTGRES_PASSWORD` and `GRAFANA_PASSWORD`.
2. **Enforce HTTPS via Nginx (`infra/nginx/prod.conf`):**
   - Terminate TLS (`443`) at Nginx and avoid exposing ports `8080`, `3000`, or `5432` publicly.
3. **Restrict `CORS_ORIGINS`:**
   - Set `CORS_ORIGINS` strictly to your deployed web origin(s) (never `*` in production).
4. **Registration Access Control:**
   - Public registration routes (`/register`, `/api/auth/register`) are blocked in `infra/nginx/prod.conf` (`302` / `403`) by default for private beta deployments.
5. **Mobile Cleartext Traffic (`usesCleartextTraffic`):**
   - Android permits HTTP cleartext solely so athletes can test against local LAN dev servers (`http://192.168.x.x:8080`). Always configure `https://<your-domain>/api` for remote deployments.
