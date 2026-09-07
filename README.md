# Attachx

<p align="center"><img src=".github/ax.svg" width="96" height="96" alt="AX ecosystem"></p>

Conversation attachment tool for AX.

The host sets `BOT_ROOT` for each run; attachx reads the workspace at `$BOT_ROOT/workspace`. Slaxi sets `AX_ARTIFACT_DIR` to a per-thread artifact directory. Enable Attachx in a bot's tool list:

```text
attachx
```

Protocol:

```sh
attachx describe
printf '{"path":"/workspace/report.pdf"}' | attachx run attach_file
```

Attachx accepts non-empty regular files inside `$BOT_ROOT/workspace`, limits them to 25 MB, and copies them into `AX_ARTIFACT_DIR`. Interfaces decide how users receive the artifact.

## Test

```sh
go test ./...
```
