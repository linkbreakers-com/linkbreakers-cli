# linkbreakers-cli

Official command line interface for the [Linkbreakers](https://linkbreakers.com) API, packaged for npm.

```bash
npm install -g linkbreakers-cli
linkbreakers version
```

On install, this package downloads the prebuilt `linkbreakers` binary for your platform (macOS, Linux and Windows on x64 or arm64) from [GitHub Releases](https://github.com/linkbreakers-com/linkbreakers-cli/releases) and verifies its SHA-256 against the release `checksums.txt`. If the download is skipped (for example with `--ignore-scripts`), it happens on first run instead.

Looking for the TypeScript SDK? That is the [`linkbreakers`](https://www.npmjs.com/package/linkbreakers) package.

## Quick start

No account and nothing to install, three steps:

```bash
# 1. A workspace and its API token
npx -y linkbreakers-cli signup --email you@example.com
# 2. A short link with a QR code (prints its id and shortlink)
npx -y linkbreakers-cli links create --destination https://example.com --name "My first link"
# 3. The QR code image: returns a signed imageUrl to download (it expires)
npx -y linkbreakers-cli links render-qrcode-images --id <link id> --items '[{}]' --format QRCODE_RENDER_FORMAT_PNG
```

`signup` saves the token and emails the person a link and a 6-digit code to claim the workspace; an unclaimed workspace is deleted with everything in it 24 hours after signup. The free plan includes 5 links a month. A QR scan adds `lbsrc=qrcode` to the destination and a direct click does not, so your own analytics can tell scans from clicks.

Have an account? Create a token at https://app.linkbreakers.com/workspace/dashboard/api-tokens, then `linkbreakers auth set-token --token <token>` or set `LINKBREAKERS_TOKEN`.

Update with `npm install -g linkbreakers-cli@latest`.

Full docs: https://linkbreakers.com/cli and https://github.com/linkbreakers-com/linkbreakers-cli
