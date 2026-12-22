# ordercli

View food orders in the terminal. Foodora supports history, tracking and reordering. The Deliveroo integration reads history and active orders. Glovo also supports cart and profile details.

Config lives in your OS config dir by default; override for testing:

```sh
./ordercli --config /tmp/ordercli.json foodora config show
```

Omit optional selectors to use their defaults. A blank or missing flag value fails before loading config or contacting a provider. For instance, `--address-id "$address"` with an empty variable stops a reorder. Use `--flag=value` for values beginning with `--`. Page sizes and limits must be positive, and offsets must be nonnegative.

## Install

```sh
brew install steipete/tap/ordercli
ordercli --version
```

Prebuilt archives for macOS, Linux, and Windows are available on the [GitHub releases page](https://github.com/steipete/ordercli/releases). The macOS binaries require macOS 13 or newer. Starting with v0.2.1, macOS binaries are Developer ID signed and notarized by Apple, so direct downloads pass Gatekeeper.

## Build

Requires Go 1.27 or newer.

The preferred build toolchain is Go 1.27.5; CI also verifies the Go 1.27.0 source minimum. macOS release checks use the Apple Silicon `xcode-27` runner, preserve the macOS 13 minimum, and execute Intel binaries under Rosetta.

```sh
go test ./...
go build ./cmd/ordercli
```

Docker:

```sh
docker build -t ordercli .
docker run --rm -v "$PWD/.ordercli:/data" ordercli foodora config show
docker run --rm -it -v "$PWD/.ordercli:/data" ordercli foodora login --email you@example.com --password-stdin --browser
```

The image includes Node 26 and Playwright Chromium for browser-backed login/status helpers. Host Chrome cookie import still needs explicit cookie DB mounts.

## Foodora

### Configure country / base URL

Bundled presets (from the APK):

```sh
./ordercli foodora countries
./ordercli foodora config set --country HU
./ordercli foodora config set --country AT
./ordercli foodora config set --country CZ
./ordercli foodora config set --country SE
./ordercli foodora config show
```

Manual:

```sh
./ordercli foodora config set --base-url https://hu.fd-api.com/api/v5/ --global-entity-id NP_HU --target-iso HU
```

### Login

`oauth2/token` needs a `client_secret` (the app fetches it via remote config). `ordercli` auto-fetches it on first use and caches it locally.

Optional override (keeps secrets out of shell history):

```sh
export FOODORA_CLIENT_SECRET='...'
./ordercli foodora login --email you@example.com --password-stdin
```

If MFA triggers and you're running in a TTY, `ordercli` prompts for the OTP code and retries automatically. Otherwise it stores the MFA token locally and prints a safe retry command (`--otp <CODE>`).

### Client headers

Some regions (e.g. Austria/mjam `mj.fd-api.com`) expect app-style headers like `X-FP-API-KEY` / `App-Name` / app `User-Agent`. `ordercli` uses an app-like header profile for `AT` by default.

For corporate flows, you can override the OAuth `client_id`:

```sh
./ordercli foodora login --email you@example.com --client-id corp_android --password-stdin
```

### Cloudflare / bot protection

Some regions (e.g. Austria/mjam `mj.fd-api.com`) may return Cloudflare HTML (`HTTP 403`) for plain Go HTTP clients.

Use an interactive Playwright session (you solve the challenge in the opened browser window; no auto-bypass):

```sh
./ordercli foodora login --email you@example.com --password-stdin --browser
```

Prereqs: `node` + `npx` available. First run may download Playwright + Chromium.

Tip: use a persistent profile to keep browser cookies/storage between runs (reduces re-challenges):

```sh
./ordercli foodora login --email you@example.com --password-stdin --browser --browser-profile "$HOME/Library/Application Support/ordercli/browser-profile"
```

### Import cookies from Chrome (no browser run)

If you already solved bot protection / logged in in Chrome, you can import the cookies for the current `base_url` host:

```sh
./ordercli foodora cookies chrome --profile "Default"
./ordercli foodora orders
```

If the bot cookies live on the website domain (e.g. `https://www.foodora.at/`), import from there and store them for the API host:

```sh
./ordercli foodora cookies chrome --url https://www.foodora.at/ --profile "Default"
```

If you have multiple profiles, try `--profile "Profile 1"` (or pass a profile path / Cookies DB via `--cookie-path`).

Temporary cookie-database copies are removed after successful or failed imports.

The cached cookie helper approves the pinned SQLite and Keychain native build scripts required by npm 12 and rebuilds them when refreshing its dependencies.

### Import session from Chrome (no password)

If you’re logged in on the website in Chrome, you can import `refresh_token` + `device_token` and then refresh to an API access token:

```sh
./ordercli foodora session chrome --url https://www.foodora.at/ --profile "Default"
./ordercli foodora session refresh --client-id android
./ordercli foodora history
```
If `session refresh` errors with “refresh token … not found”, that site session isn’t valid for your configured `base_url` (common for some regions).

### Orders

Expired Foodora sessions refresh automatically. If the server omits a replacement refresh token, the existing token is retained. Refreshed credentials are saved before fetching orders, so a failed order request does not discard the session.

```sh
./ordercli foodora orders
./ordercli foodora orders --watch
./ordercli foodora history
./ordercli foodora history --limit 50
./ordercli foodora history show <orderCode>
./ordercli foodora history show <orderCode> --json
./ordercli foodora order <orderCode>
./ordercli foodora logout
```

### Reorder (add to cart)

Safe default (preview only):

```sh
./ordercli foodora reorder <orderCode>
```

Actually call `orders/{orderCode}/reorder` (adds to cart; does not place an order):

```sh
./ordercli foodora reorder <orderCode> --confirm
```

With multiple addresses the CLI prefers the selected address, then the default. Pass an explicit ID to override that choice or when neither is set.

```sh
./ordercli foodora reorder <orderCode> --confirm --address-id <id>
```

## Deliveroo

`history` requires a valid bearer token. `orders --json` prints the active orders response when a token is set, or the parsed public status page otherwise. The parser accepts delivery and order details in either order. Apply vouchers or discount codes at checkout in Deliveroo’s app or website.

```sh
export DELIVEROO_BEARER_TOKEN='...'
export DELIVEROO_COOKIE='...' # optional
./ordercli deliveroo config set --market uk
./ordercli deliveroo history
./ordercli deliveroo orders --once --json
unset DELIVEROO_BEARER_TOKEN
./ordercli deliveroo orders --browser atlas
./ordercli deliveroo orders --status-url 'https://deliveroo.co.uk/orders/.../status?...'
```

`orders` looks for the most recent Deliveroo status URL in Atlas or Chrome history when no bearer token is present, then renders the page in headless Chromium and extracts the order details.

## Glovo

Glovo requires a valid access token. The CLI stores it in the config file, masks it in `config show`, and saves a device URN for repeat requests. Use the complete numeric ID from `glovo history` with `glovo order`. The lookup searches the 50 most recent orders.

```sh
./ordercli glovo config set --city-code MAD --country-code ES --language en
./ordercli glovo config set --lat 40.4168 --lon -3.7038
./ordercli glovo session '<access_token>'
./ordercli glovo history
./ordercli glovo order <orderID>
./ordercli glovo orders
./ordercli glovo cart
./ordercli glovo me
./ordercli glovo logout
```

Use `ordercli glovo orders --watch --json --interval 30` to stream successive JSON snapshots. Polling errors go to stderr. Glovo intervals are positive whole seconds. Coordinates must be finite and within ±90 degrees latitude and ±180 degrees longitude.

## Safety

This talks to private APIs. Use at your own risk; rate limits / bot protection may block requests.
