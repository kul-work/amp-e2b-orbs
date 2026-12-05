# Self-hosted Orbs of Amp in E2b used in Windows

This guide covers https://ampcode.com/docs/orbs/self-hosted but configured in a Windows environment.

## Prerequistes

Node.js and go installed.

Configure those env vars:

```text
AMP_ORB_PROVIDER_TOKEN = aop_live_L-e96...
E2B_API_KEY = esb_4ab...
E2B_TEMPLATE = amp-orbs
```


- Get the `AMP_ORB_PROVIDER_TOKEN` from https://ampcode.com/settings/orbs -> Add provider
- Get the `E2B_API_KEY` from https://console.e2b.dev/ -> API keys
- `E2B_TEMPLATE` is a own custom label.


## Make e2b a template

Uses a 4 cores CPU and 8 GB RAM for spawned orbs.

```cmd
nmp install e2b

e2b template create amp-orbs --dockerfile e2b.Dockerfile --cpu-count 4 --memory-mb 8192 --ready-cmd true
```

## Compile a dispatch.mjs go wrapper

See wrapper/README.md .

## Start orb provider

```cmd
node dispatch.mjs &
amp orb provider dispatch.exe
```

## Use the orbs

Now in Amp under Orb you should see the provider you just configured and lounched on your own machine running on Windows.