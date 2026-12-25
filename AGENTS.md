# AGENTS.md

## Auto-Deployment Notice

- **This repository automatically deploys to production (`https://cciicc.cc`) when changes are pushed to `master`.**
- Deployment runs on Google Compute Engine (`project: one-lm`, `instance: instance-20261012-120550`, `zone: us-west1-b`):
  - `auto-fetch-watcher.timer` polls `origin/master` every ~5 minutes.
  - On new commits, `auto-fetch-watcher.sh` runs `/home/hhammer1234/all-service-fetch.sh cciicc`, which executes `go test ./...`, builds the binary (with `GOTOOLCHAIN=auto`), and restarts `cciicc.service` (listening on port `30001` behind Caddy).
  - If invoking `systemctl --user` manually over SSH via `sudo -u hhammer1234`, pass `XDG_RUNTIME_DIR=/run/user/$(id -u hhammer1234)`.

## Before Pushing to `master`

1. Always treat every push to `master` as a live production release.
2. Run verification locally first:
   - `go vet ./...`
   - `go test -count=1 ./...`
   - `go build -o cciicc main.go` (or Windows equivalent) and `node --check wwwfiles/assets/content.js` when editing JS
3. Verify cross-platform compilation (`GOOS=linux GOARCH=amd64 go build -mod=readonly -o /dev/null main.go`) when modifying Go code or OS-specific files.
4. Never commit runtime or secret files (`*.data`, `*.log`, `*.exe`, `cciicc`, `.csrf_key`, `wwwfiles/host_file/*`, `wwwfiles/assets/space_qr/*`).
5. For UI/UX or media sync changes, verify against a local server first and clean up any temporary test spaces created on `https://cciicc.cc`.

## Project Conventions

- **Runtime & Dependencies**: Go `1.25.0+` single binary serving static HTML/CSS/JS (no frontend bundler). Keep external Go dependencies minimal (currently `github.com/gorilla/websocket` and `github.com/skip2/go-qrcode`); CSRF protection uses stdlib `net/http.CrossOriginProtection`.
- **Security**:
  - Maintain strict CSP (`script-src 'self'`), HSTS, `nosniff`, `X-Frame-Options: DENY`, and `Referrer-Policy`.
  - Keep `AssetsHanlder` strictly confined to `wwwfiles/assets/` using POSIX `path.Clean` (avoid `filepath.Clean` on leading-slash URLs to prevent Windows UNC bugs).
  - Generic uploads (`SP_FILESTATUS_DOWNLOAD`) are stored on disk as `<spaceID>.bin` with OS-specific hardening (`storage/file_security_unix.go` `0600`, `storage/file_security_windows.go` NTFS Mark-of-the-Web `:Zone.Identifier`) and served with `application/octet-stream`, `attachment`, `nosniff`, `X-Download-Options: noopen`, and `Content-Security-Policy: default-src 'none'; sandbox`.
- **UI & Assets**:
  - High-contrast Monochrome Pro design with clear Korean text buttons and official monochrome `cciicc` logo (`wwwfiles/assets/brand/`).
  - Theme follows the OS system color scheme automatically (`<meta name="color-scheme" content="light dark">` + CSS `light-dark()`); do **not** add a manual dark/light toggle.
  - Self-hosted fonts (`Spoqa Han Sans Neo`, SIL OFL 1.1) and `pdf.js` (Apache-2.0) live under `wwwfiles/assets/` along with their full license texts (`OFL.txt`, `pdfjs-LICENSE.txt`).
- **Timestamps**: Store chat timestamps as UTC RFC3339 on the server and format to the user's browser local timezone on the client.
