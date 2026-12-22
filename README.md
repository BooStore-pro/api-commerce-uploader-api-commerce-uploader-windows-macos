# Boostore.pro Manager (Go)

Portable single-binary web interface for importing, exporting and managing a **Boostore.pro** site through the **Commerce API**. No PHP, OpenServer, Apache or Node.js is required.

- Ready executables for Windows / macOS (Intel and Apple Silicon)
- Embedded web interface, opens automatically at `http://127.0.0.1:8787`
- Local config and downloaded files stay next to the executable in `boostore-data/`
- 7 interface languages: Русский, English, Українська, Polski, Deutsch, Français, Español
- Sections: blog articles, blog catalog categories, pages, blocks/menus, products, shop categories, producers, collections, reviews/comments, site CSS style (`style.css`)
- Download, edit local files, upload selected files, dry run, batch requests, full sync (“All data”), CSS download/edit/upload with confirmation

## Download Ready Builds

Ready-to-run files are published here:

**https://github.com/BooStore-pro/api-commerce-uploader-api-commerce-uploader-windows-macos**

That repository contains **only compiled files** (Windows `.exe` and macOS binaries) — **there is no source code there**, and you do **not** need Go, PHP, OpenServer, Apache or Node.js to run them.

Files to download:
- `BoostoreManager-Windows-x64.exe` — Windows x64
- `BoostoreManager-macOS-AppleSilicon` — macOS M1–M4
- `BoostoreManager-macOS-Intel` — macOS Intel

Just download the file for your OS and follow **Quick Start** below.

## Build From Source (for developers only)

This section is only for developers who have the source code. It is not needed to use the published builds. Requires Go 1.22+ (Go 1.23 recommended).

```bash
# Windows x64
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o BoostoreManager-Windows-x64.exe .

# macOS Intel
GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o BoostoreManager-macOS-Intel .

# macOS Apple Silicon
GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o BoostoreManager-macOS-AppleSilicon .
```

The GitHub Actions workflow in `.github/workflows/build.yml` builds all targets on push/tag or manually and uploads artifacts; tag builds are attached to GitHub Releases.

## Quick Start

### Windows

1. Use `BoostoreManager-Windows-x64.exe`.
2. Double-click the file. A console window opens and the browser starts at `http://127.0.0.1:8787`.
3. If Windows Firewall asks for access, allow it for **Private networks** only (the app listens on `127.0.0.1`).
4. Add your site domain, save the API key for the needed section, then download/upload files.
5. Keep the console window open while using the app; closing it stops the local server.

### Windows SmartScreen warning

The executable is not code-signed, so Windows may show **“Windows protected your PC”**. This is normal for unsigned builds. Use one of these methods:

1. **Per-file bypass (recommended):**
   - Click **More info** → **Run anyway**.
2. **If “Run anyway” is not shown, or Windows says the file is blocked:**
   - Right-click the `.exe` → **Properties** → check **Unblock** at the bottom → **Apply** → **OK**.
   - Or open PowerShell in the file folder and run:
     ```powershell
     Unblock-File .\BoostoreManager-Windows-x64.exe
     ```
3. **Temporarily disable SmartScreen reputation checks on your own PC (use only if the steps above do not work):**
   - Open **Windows Security** → **App & browser control** → **Reputation-based protection** → **Settings**.
   - Turn off **Check apps and files** and **Potentially unwanted app blocking**.
   - You can turn them back on after launching the app.
   - If Windows 11 shows **Smart App Control** blocking the app, disabling it is in **Windows Security → App & browser control → Smart App Control** (turning it off is not easily reversible; do this only if you understand the risk).
4. Do **not** disable protection permanently for other users. For public distribution without warnings, sign the executable with a code-signing certificate (OV/EV, Microsoft Trusted Signing, or SignPath for open-source).

### macOS

1. Choose the correct file:
   - `BoostoreManager-macOS-AppleSilicon` for Apple Silicon (M1/M2/M3/M4);
   - `BoostoreManager-macOS-Intel` for Intel Macs.
2. Try to open it:
   - **Right-click → Open**, then confirm **Open**;
   - or open **System Settings → Privacy & Security** and click **Open Anyway** for the blocked app.
3. If macOS still says the app is damaged/unidentified, remove the quarantine flag in Terminal:
   ```bash
   xattr -d com.apple.quarantine ./BoostoreManager-macOS-AppleSilicon
   ```
4. Allow the app in the firewall dialog if shown; the browser opens `http://127.0.0.1:8787`.

Unsigned macOS builds cannot be fully “accepted” by Gatekeeper without an Apple Developer ID certificate and notarization; the steps above are the local bypass for your own machine.

## Run From Terminal (optional)

```bash
./BoostoreManager-Windows-x64.exe
# optional flags:
# -addr 127.0.0.1:8787   local listen address
# -data boostore-data    data directory (relative to executable or absolute)
# -no-open               do not open browser automatically
```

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
