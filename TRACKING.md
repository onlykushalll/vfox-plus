# Tracking vfox-erlang#33 and vfox#817

This document tracks the status of [vfox-erlang#33](https://github.com/version-fox/vfox-erlang/issues/33) and its dependency on [vfox#817](https://github.com/version-fox/vfox/pull/817). The goal is to track these issues until both parts are fixed in released versions, and the workarounds in vfox-plus can be removed.

## Issue Summary

vfox-erlang#33 is about `USE_PREBUILT_OTP`, in two parts:

- **Install: fixed.** The value is checked before the version list is read, so an invalid value gets one message that names the supported values. This is in vfox-erlang 1.2.3, released on 2026-11-22.
- **Search: open.** With a warm vfox search cache, `vfox search erlang` lists the cached releases for any value of the variable, and it accepts an invalid value. The plugin cannot fix this, because vfox returns a cached `Available` result without calling the hook.

The vfox side is [vfox#816](https://github.com/version-fox/vfox/issues/816), which is open. Its fix is [vfox#817](https://github.com/version-fox/vfox/pull/817): it is not merged, and it has changes requested. The latest vfox release is 1.1.0, and vfox `main` at `90a96e1` does not have the fix.

## Checklist

- [x] vfox-erlang#33, install part: fixed in vfox-erlang 1.2.3.
- [ ] vfox#817 is merged, and a released vfox version contains it.
- [ ] With that release, a search after a plain search prints the prebuilt list for `USE_PREBUILT_OTP=ubuntu-24.04`, the same as a cold search, and `USE_PREBUILT_OTP=true` is refused.
- [ ] vfox-erlang's `docs/prebuilt.md` and `docs/troubleshooting.md` no longer tell users to turn the search cache off.
- [ ] vfox-erlang#33 is closed.

## When an item is fixed, update vfox-plus to match

When the checklist items are completed, update the following files in vfox-plus:

- `mygo/core/profile/erlang.go`: remove the search-cache tip, in English and Chinese. It says the cache does not depend on `USE_PREBUILT_OTP`, and it tells users to turn the cache off.
- `docs/en/user/using.md` and `docs/zh-CN/user/using.md`: remove the sentence in the Erlang section that tells users to turn the search cache off before they use prebuilt releases.
- `docs/en/dev/vfox-cli-contract.md` and `docs/zh-CN/dev/vfox-cli-contract.md`: the sentences that say vfox keeps a search answer per list of arguments whatever the environment says, so a changed mirror shows only after the cache expires. After the fix, that holds only for a hook that reads no environment variable, so rewrite them.
- `mygo/core/vfox/cli.go`, the comment on `SearchVersions`: it says vfox keeps one answer per list of arguments. Update it the same way.

## Status

- Last checked: 2026-11-22
- vfox version: 1.1.0
- vfox-erlang version: 1.2.3
- vfox#817 status: not merged

## Notes

Check a box when a released version of vfox contains the fix. Confirm the fix with that release, not with `main`.