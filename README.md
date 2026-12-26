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
