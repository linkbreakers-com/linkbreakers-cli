# Linkbreakers CLI

Official command line interface for the Linkbreakers API.

The binary name is `linkbreakers`. Every API operation is a command, generated from the API's OpenAPI document, so the CLI always matches the API: when the API gains an operation, the next release has the command.

```bash
linkbreakers signup --email you@example.com          # a workspace and its token, in one step
linkbreakers links create --destination https://example.com --name "Launch link"
linkbreakers links list --page-size 20
linkbreakers analytics get-top-links
echo "Book here: https://example.com/booking" | linkbreakers shorten   # every link in a message, shortened
```

## Quick start for AI agents

No account and nothing to install, three steps:

```bash
# 1. A workspace and its API token
npx -y linkbreakers-cli signup --email you@example.com
# 2. A short link with a QR code (prints its id and shortlink)
npx -y linkbreakers-cli links create --destination https://example.com --name "My first link"
# 3. The QR code image: returns a signed imageUrl to download (it expires)
npx -y linkbreakers-cli links render-qrcode-images --id <link id> --items '[{}]' --format QRCODE_RENDER_FORMAT_PNG
```

The free plan includes 5 links a month. A QR scan adds `lbsrc=qrcode` to the destination and a direct click does not, so your own analytics can tell scans from clicks. Scan and visit numbers: `linkbreakers analytics get-events-metric --link-id <link id>` (a new scan takes about a minute to show).

`signup` creates a free workspace, saves its API token, and emails the person a link and a 6-digit code to claim it. They go only to that inbox, never back to the agent, so claiming also verifies the address. Until it is claimed, the token can create and manage links, QR codes, workflows and page themes and read analytics; an unclaimed workspace is deleted with everything in it 24 hours after signup. Every command run in the meantime reminds you on stderr, and once the person claims it the saved token is upgraded automatically. `linkbreakers claim --wait` waits for the claim.

## Installation

### Homebrew (macOS and Linux)

```bash
brew install linkbreakers-com/tap/linkbreakers
```

### npm (any OS with Node.js 18+)

```bash
npm install -g linkbreakers-cli
```

The npm package downloads the prebuilt binary for your platform from GitHub Releases and verifies it against the release `checksums.txt`. Note that the npm package `linkbreakers` is the TypeScript SDK; the CLI is `linkbreakers-cli`.

### Install script (macOS and Linux)

```bash
curl -fsSL https://cli.linkbreakers.com/install.sh | bash
```

The installer detects OS and architecture and installs the latest GitHub Release.

### Windows (PowerShell)

Use npm, or download the binary directly:

```powershell
$version = "<version>"
Invoke-WebRequest -Uri "https://github.com/linkbreakers-com/linkbreakers-cli/releases/download/v$version/linkbreakers-cli_${version}_windows_amd64.zip" -OutFile "linkbreakers.zip"
Expand-Archive -Path "linkbreakers.zip" -DestinationPath ".\\linkbreakers"
Move-Item ".\\linkbreakers\\linkbreakers.exe" "$HOME\\bin\\linkbreakers.exe"
```

Replace `<version>` with a real release like `1.140.0`. All archives are on the [Releases page](https://github.com/linkbreakers-com/linkbreakers-cli/releases).

## Updating

The CLI checks periodically for new releases and tells you how to update for the way it was installed:

- Homebrew: `brew upgrade linkbreakers`
- npm: `npm install -g linkbreakers-cli@latest`
- Install script or direct download: `linkbreakers self-update` (or rerun the installer)

## Authentication

- No account yet: `linkbreakers signup --email <email>`.
- Existing account: create a token at https://app.linkbreakers.com/workspace/dashboard/api-tokens, then `linkbreakers auth set-token --token <api-token>` or set `LINKBREAKERS_TOKEN`.

Optional overrides:

- `LINKBREAKERS_BASE_URL`
- `LINKBREAKERS_AGENT_BASE_URL` (where `signup` registers, `https://mcp.linkbreakers.com` by default)

## Commands

`linkbreakers <service> <operation>`, one per API operation: `linkbreakers links create`, `linkbreakers workflow-steps update`, `linkbreakers analytics get-breakdown`, and so on. `--help` on any of them lists the flags, read from the request's fields.

- Scalar fields are flags: `--destination`, `--qrcode-enabled=false`, `--page-size 20`.
- List fields repeat: `--tags spring --tags print`.
- Structured fields take JSON: `--metadata '{"campaign":"spring"}'`.
- `--data` takes the whole body as JSON, `@file.json`, or `-` for stdin; flags set fields on top of it.

Output is JSON. An API error prints its code and message, which say what to do next. The lists that can also export CSV (`events list`, `visitors list`, `visitors search`) print the JSON page, or with `--response-format RESPONSE_FORMAT_CSV` the CSV itself.

Written by hand, because they are not API operations: `signup`, `claim`, `auth set-token|status|clear`, `completion`, `self-update`, `version`. `shorten` is written by hand too, to read stdin and print plain text.

### Shorten every link in a message

`linkbreakers shorten` replaces every http(s) address in a message (plain text, Markdown or HTML) with a short link, in one call, and prints the message back. The text is the argument or what is piped to stdin.

```bash
echo "Hi Jane, book here: https://example.com/booking." | linkbreakers shorten
linkbreakers shorten --recipient jane@example.com --workflow-from <link id> --campaign winter-sms < message.txt
linkbreakers shorten --domain go.acme.com --json < email.html
```

- Punctuation after an address stays outside it, and the workspace's own short links (its default and custom domains) are left as they are.
- The same address in the same `--campaign` reuses its link. With `--recipient` (an email, a phone number or your own id), each person gets links of their own, and opening one identifies the visitor as that person.
- `--workflow-from` gives every new link a copy of a link's workflow (forms, pages, conditions) ending on its own address: a link id, or `@file.json` with what `linkbreakers workflow-steps export` printed.
- `--domain` takes a custom domain's name or id, `--tags` tags the new links, `--json` prints each address with its short link.
- Up to 50 distinct addresses per call, 10 with `--workflow-from`; split longer texts. Up to 100,000 characters. New links cost what creating a link costs; when credits run out the links that fit are created, and every address left as it was is listed on stderr (or in the JSON) with the reason.
- Works with the token `signup` saves. Calls `POST /v1/links/shorten-text`.

## Docs for LLMs

This repo includes:

- `linkbreakers help`
- per-command markdown docs in `docs/commands/`
- `llms.txt` at repo root

To regenerate docs after CLI changes:

```bash
go run ./cmd/linkbreakers gendocs
```

## Releases

Releases are automated through GitHub Actions:

1. The API repo dispatches `update-sdk`.
2. This repo fetches the latest Swagger version.
3. The commands are regenerated from the OpenAPI spec (`scripts/generate-commands.sh`, which runs `internal/gen/commands`).
4. Command docs are regenerated.
5. A git tag is created.
6. GoReleaser publishes macOS, Linux, and Windows binaries to GitHub Releases and the Homebrew cask to `linkbreakers-com/homebrew-tap`.
7. The [`npm/`](./npm) wrapper is published to npm as `linkbreakers-cli` with the same version, through npm trusted publishing (no token). A failure there does not block the GitHub release; it opens a `release-failure` issue.

Publishing to Homebrew needs the `HOMEBREW_TAP_SSH_KEY` repository secret (private half of a write deploy key on `linkbreakers-com/homebrew-tap`).

## Local Development

```bash
make generate
make docs
make test
make build
```
