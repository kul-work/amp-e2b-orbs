# Self-Hosted Amp Orbs on E2B (Windows)

This guide covers configuring [self-hosted Amp Orbs](https://ampcode.com/docs/orbs/self-hosted) with E2B on Windows.

## Prerequisites

Node.js and Go installed.

Configure these environment variables:

```text
AMP_ORB_PROVIDER_TOKEN=aop_live_L-e96...
E2B_API_KEY=e2b_4ab...
E2B_TEMPLATE=amp-orbs
```

- Get `AMP_ORB_PROVIDER_TOKEN` from https://ampcode.com/settings/orbs -> Add provider
- Get `E2B_API_KEY` from https://console.e2b.dev/ -> API keys
- `E2B_TEMPLATE` is your own custom template name.

## Create an E2B template

The Dockerfile pins the Amp image by digest with Node.js 26.15.1 for [CVE-2026-143945](https://nodejs.org/en/blog/vulnerability/december-2026-json-parse-vulnerability). When refreshing the image, review the new digest and update the version check together. The pin prevents automatic upstream updates.

The build makes `/usr/local`, `/usr/local/bin` and the Node executable root-owned with mode `0755`, then checks Node as `user`. Install personal commands in `~/.local/bin` instead of writing to `/usr/local/bin`. This protects the default Node path from unprivileged writes, not from `sudo` or a different Node earlier on `PATH`.

Before switching `E2B_TEMPLATE`, verify `node -v` and `stat -c '%U:%G %a %n' /usr/local /usr/local/bin /usr/local/bin/node` as `user` in a fresh test sandbox. Confirm Amp bootstrap works. Reconnecting to a running or paused sandbox keeps its existing filesystem. The Windows dispatcher uses its own Node installation.

Allocates 4 CPU cores and 8 GB of RAM for spawned orbs.

```cmd
npm install e2b

e2b template create amp-orbs --dockerfile e2b.Dockerfile --cpu-count 4 --memory-mb 8192 --ready-cmd true
```

## Compile the Go wrapper for `dispatch.mjs`

See [wrapper/README.md](wrapper/README.md).

## Start the orb provider

`dispatch.exe` automatically invokes `node dispatch.mjs` for each orb operation, so you only need to start the provider:

```cmd
amp orb provider dispatch.exe
```

## Use the orbs

Now in Amp under **Orbs**, you should see the provider you just configured and launched on your Windows machine.
