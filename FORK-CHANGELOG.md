# TUIOS fork changelog

This file records changes specific to [bigbes/tuios](https://github.com/bigbes/tuios), separately from upstream release notes.

## Federated sidebar

- **Sessions:** `local` and linked hosts keep their space headings even when the client attaches to another machine. Use **Change space…** in a session row’s context menu, or **Change session space…** in the palette for the current session. A new name creates a space; an empty name removes the session from its space.
- **Agents:** the rail’s `agents` section includes agents from every linked machine in the `all` view. Use **Copy chat address** or press `c` on a selected row to copy the address reported by that machine’s `agents-chat` listener.
- **Terminals:** the scrollable `terminals` section lists named panes across sessions and hosts. Host prefixes use the shortest common width that distinguishes them (`l/b`, or `lo/ba/bu`). The most recently visited panes appear first across machines; the client remembers that order across reconnects and restarts.

## Fork builds

Each push to `main` publishes the pushed commit as `v<upstream-version>.<commit-count>`. The count is the number of commits reachable from that commit but not from its nearest reachable upstream release tag. Fork release tags are not used as the base for the next version. Releases include pure-Go macOS and Linux archives for amd64 and arm64 plus `checksums.txt`. They do not publish to Homebrew, AUR, or a container registry.
