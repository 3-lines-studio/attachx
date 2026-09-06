# Attachx

<p align="center"><img src=".github/ax.svg" width="96" height="96" alt="AX ecosystem"></p>

Conversation attachment tool for AX.

The host sets `AX_WORKSPACE` and `AX_ARTIFACT_DIR` for each run (Slaxi sets a per-thread artifact directory). Enable Attachx in a bot's tool list:

```text
attachx
```

Protocol:

```sh
attachx describe
printf '{"path":"/workspace/report.pdf"}' | attachx run attach_file
```

Attachx accepts non-empty regular files inside `AX_WORKSPACE`, limits them to 25 MB, and copies them into `AX_ARTIFACT_DIR`. Interfaces decide how users receive the artifact.

## Test

```sh
go test ./...
```
