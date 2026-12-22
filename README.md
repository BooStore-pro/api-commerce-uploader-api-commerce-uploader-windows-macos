# Boostore.pro Manager (Go)

Portable single-binary web interface for importing, exporting and managing a **Boostore.pro** site through the **Commerce API**. No PHP, OpenServer, Apache or Node.js is required.

- One executable for Windows / macOS (Intel and Apple Silicon)
- Embedded web interface, opens automatically at `http://127.0.0.1:8787`
- Local config and downloaded files stay next to the executable in `boostore-data/`
- 7 interface languages: Русский, English, Українська, Polski, Deutsch, Français, Español
- Sections: blog articles, blog catalog categories, pages, blocks/menus, products, shop categories, producers, collections, reviews/comments, site CSS style (`style.css`)
- Download, edit local files, upload selected files, dry run, batch requests, full sync (“All data”), CSS download/edit/upload with confirmation

## Build

Requires Go 1.22+ (Go 1.23 recommended).

```bash
# Windows x64
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/boostore-manager-windows-amd64.exe .

# macOS Intel
GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/boostore-manager-darwin-amd64 .

# macOS Apple Silicon
GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/boostore-manager-darwin-arm64 .
```

On Windows PowerShell:

```powershell
$env:GOOS="windows"; $env:GOARCH="amd64"; go build -trimpath -ldflags="-s -w" -o dist/boostore-manager-windows-amd64.exe .
```

The GitHub Actions workflow in `.github/workflows/build.yml` builds all targets on push/tag or manually and uploads artifacts; tag builds are attached to GitHub Releases.

## Run

Double-click the executable, or:

```bash
./boostore-manager-windows-amd64.exe
# optional flags:
# -addr 127.0.0.1:8787   local listen address
# -data boostore-data    data directory (relative to executable or absolute)
# -no-open               do not open browser automatically
```

### macOS Gatekeeper

Unsigned macOS builds may be blocked on first launch. Right-click the file → **Open**, or remove quarantine:

```bash
xattr -d com.apple.quarantine ./boostore-manager-darwin-arm64
```

### Windows SmartScreen

Unsigned Windows builds may show a SmartScreen warning. Click **More info → Run anyway** or sign the executable for distribution.

## Configuration and Data

- API keys are **never hardcoded**. They are entered in the web interface and stored locally in `boostore-data/config.json` (created at runtime, ignored by Git).
- Downloaded files are stored in `boostore-data/<domain>/<section>/` as HTML files with meta tags; CSS is stored in `boostore-data/<domain>/style.css`.
- Example structure (no real keys): `config.example.json`
- To change the data location use `-data /path/to/folder`.
- Do not commit `boostore-data/`, `config.json` or real API keys. Use `config.example.json` only as a template.

## API Access

Base URL: `https://<domain>/api/commerce/`

Authorization: `Authorization: Bearer <API_KEY>` (or `?consumer_secret=<API_KEY>`).

Key types used by the interface:

| Type | Purpose |
|---|---|
| 1 | Full access (read + write everything) |
| 2 | Read all data |
| 4 | Read all + write products, shop categories, producers, collections |
| 7 | Read all + write blog articles (`/blog/articles`) |
| 8 | Read all + write pages (`/pages`) |
| 9 | Read all + write blocks/menus (`/blocks`) |
| 10 | Read all + write reviews/comments (`/comments`) |
| 11 | Read all + write blog catalog categories (`/blog/categories`) |
| 12 | Read all + write site CSS styles (`/styles`) |

For CSS upload you need key type **12** (or full access type 1); a blog-articles key can read CSS but cannot write it.

Docs: https://boostore.pro/en/docs/api-integration/#hotengine-CommerceAPI

## Local File Format

- Regular records: `<domain>/<section>/{id}-{name}-{language}.html`
- HTML files contain `<meta name="field" content="...">` tags and content after `<!-- CONTENT SEPARATOR BELOW -->`
- CSS section: single file `<domain>/style.css`
- Upload sends selected local files; **Dry run** checks without API requests.
- Deleting a record: add `<meta name="delete" content="true">` and keep its `id`.

## Git / Release Notes

- Commit only source files (`main.go`, `*.go`, `web/`, `go.mod`, `README.md`, `config.example.json`, `.gitignore`, `.github/`).
- Never commit `boostore-data/`, `config.json`, downloaded site content, API keys or `.exe` / macOS binaries.
- Publish compiled binaries in **GitHub Releases** via the tag workflow, not in the branch.
- If an API key ever appeared in a commit, revoke and reissue it on the server immediately.
