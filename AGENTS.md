# Working in this repository

## Android

- Build and test the phone app (`mygo/phone`) in GitHub Actions
  (`.github/workflows/phone.yml`), not on this machine: no local Gradle builds,
  no local emulator. Its Go tests (`go test ./phone/...`) run anywhere.

## Commits

- A commit carries the people who wrote and reviewed the change. Do not add
  `Co-authored-by` trailers for AI agents or tools, such as `opencode`.
  An assistant that typed the change is not its author; the repository
  workflow rejects such trailers.
