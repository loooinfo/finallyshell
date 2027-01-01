<p align="center"><img src="resources/icon.png" width="72" height="72" alt="Finallyshell icon"></p>
<h1 align="center">Finallyshell · Personal fork</h1>
<p align="center">
  <a href="https://github.com/loooinfo/finallyshell/releases/tag/v0.6.3-custom.20270101.1"><img src="https://img.shields.io/github/v/release/loooinfo/finallyshell?label=Latest&amp;color=2563eb" alt="Latest personal release"></a>
  <a href="https://github.com/loooinfo/finallyshell/tree/custom"><img src="https://img.shields.io/badge/branch-custom-16a34a" alt="custom branch"></a>
  <img src="https://img.shields.io/badge/Windows-x64-64748b" alt="Windows x64">
  <img src="https://img.shields.io/badge/macOS-arm64-64748b" alt="macOS arm64">
  <img src="https://img.shields.io/badge/updates-manual-64748b" alt="Manual updates">
</p>

<p align="center"><b>English</b> · <a href="README.md">简体中文</a><br>
<a href="https://github.com/loooinfo/finallyshell/releases/tag/v0.6.3-custom.20270101.1">Download the latest personal release</a> · <a href="CHANGELOG.md">Changelog</a> · <a href="docs/en/features.md">Feature documentation</a></p>

A personal SSH client fork of [TooonyChen/finallyshell](https://github.com/TooonyChen/finallyshell), maintained by [loooinfo](https://github.com/loooinfo). The default `custom` branch adds independent session grids, encrypted quick-command sync, Windows administrator terminals and audited fixes. `main` tracks upstream.

## Upstream and fork compared

Reviewed on **2027-01-01** against upstream main [`faa4c56`](https://github.com/TooonyChen/finallyshell/commit/faa4c56a7093a84e829ae29599d466088aa128a6). Upstream's latest stable is **0.6.1**; its latest published preview is **0.6.2-preview.2**. This fork includes that main commit and the additions below.

| Capability | Upstream main `faa4c56` | Personal `custom` branch |
|---|---|---|
| Terminal splits | Multiple shells within one SSH session | Keeps those splits; also shows **independent server and local sessions together in 2 / 4 / 6 / 8-cell grids** |
| Grid navigation and command scopes | No independent-session grid | Pages for all open sessions, machine-name ordering, cell numbers, rotation, drag swaps, enlargement and focus mode; send to current session, visible page or all grid pages ([PR #324](https://github.com/TooonyChen/finallyshell/pull/324)) |
| Quick-command cloud sync | Syncs connections and settings; commands remain local | Adds encrypted command/group/order sync through GitHub Gist, WebDAV and S3-compatible storage; preserves local commands through failed sync/recovery |
| Windows local administrator terminals | Ordinary local terminals | Adds UAC elevation, reconnect, per-session splits and window moves |
| Changed SSH host keys | Rejects the mismatch; no in-app replacement flow | Shows saved/new fingerprints and cache path; requires verification before replacing only that host's keys; keeps hashed hostnames and rejects detected external file edits ([PR #377](https://github.com/TooonyChen/finallyshell/pull/377)) |
| Updates and release provenance | Upstream update channel | Manual downloads from this fork; Windows ZIP and Mac DMG include SHA-256 and build provenance; release requires the latest upstream main to be included |

## See the session-grid difference

Upstream already supports splitting one SSH session into multiple shells. The added grid arranges **different connections** in one window: each cell retains its own terminal and connection, and the active cell selects its server monitor and file panel.

| Upstream: main window | Fork: four independent sessions |
|---|---|
| ![Upstream main window](docs/screenshots/upstream-main-faa4c56-en.png) | ![Four independent session cells](docs/screenshots/session-grid-en.png) |

The upstream image is copied unchanged from that commit's documentation. Fork images are rendered by current UI tests with demo terminal data; they show actual controls and layouts.

**More sessions than cells:** switch pages without reconnecting. The screenshot shows page 2 of an eight-session, four-cell grid, with permanent cell markers.

![Paged session grid](docs/screenshots/session-grid-pages-en.png)

<details>
<summary>Eight-cell focus mode and explicit command scopes</summary>

![Eight-cell focus mode](docs/screenshots/session-grid-focus-en.png)

![Current session, visible page or all pages](docs/screenshots/session-grid-command-scopes-en.png)

</details>

## Names-only commands and host-key verification

Enable **Names only** in the Commands toolbar to hide previews and line counts. The complete command remains available in the tooltip, search, editor and send action. This feature is now included upstream through PR #378, retaining the default display. The preference is saved locally and applies to separate panel windows; a failed save restores the previous display and reports the error.

![Names-only quick commands](docs/screenshots/quick-command-names-only-en.png)

After a server reinstall or key rotation, compare the saved/new fingerprints and verify the new key before replacing it. Reject or Escape preserves the cache. The default Windows cache is `%APPDATA%\finallyshell\known_hosts`. Refresh retains hashed hostnames, checks the exact file snapshot before replacement and bounds the old-fingerprint list so actions stay visible. The combined #360 / #361 rekey fix avoids repeat prompts for an already trusted key.

![Changed host-key verification](docs/screenshots/host-key-changed-en.png)

## Included upstream updates

Includes upstream main `faa4c56`: MyGo 1.0, a copy/paste/find toolbar beside selected terminal text (#388), unique host/folder IDs (#363), active-download keepalive fixes (#364) and faster editor line-ending status (#366). Names-only commands (#378, including save-failure rollback) and trusted-host rekey handling (#361) are now merged upstream and are no longer fork-only features.

Previously inherited group drag ordering (#352), sidebar selection styles (#341), cursor styles (#349), terminal/SFTP directory following (#350), native delete menus (#344) and file-conflict handling (#354) remain included. The remaining command-sync addition includes synchronizing group order.

## Download and update

**Windows x64 personal release `0.6.3-custom.20270101.1`:** [Download the ZIP](https://github.com/loooinfo/finallyshell/releases/download/v0.6.3-custom.20270101.1/finallyshell-0.6.3-custom.20270101.1-windows-amd64.zip) · [Release notes and checksum](https://github.com/loooinfo/finallyshell/releases/tag/v0.6.3-custom.20270101.1).

Extract the complete ZIP, keep `ghostty-vt.dll` beside `Finallyshell.exe`, and run the executable. Automatic updates are disabled; download future personal releases here manually.

**macOS Apple Silicon (arm64) personal release `0.6.3-custom.20270101.1`:** [Download the DMG](https://github.com/loooinfo/finallyshell/releases/download/v0.6.3-custom.20270101.1/finallyshell-0.6.3-custom.20270101.1-arm64.dmg). Open the DMG, drag `Finallyshell.app` into Applications, then launch it.

The arm64 DMG is cross-built on an Intel runner; its architecture, signature and contents are verified, with a same-source Intel startup check. Arm64 startup is not directly tested. The Mac app is ad hoc signed and not notarized by Apple. If blocked on first launch, choose Open Anyway in System Settings → Privacy & Security.

The base is the highest published upstream base version (including previews) plus **0.0.1**: `0.6.2-preview.2` → **0.6.3**. Personal revisions increase only `-custom.YYYYMMDD.N`. Each newly published personal release is explicitly marked as GitHub **Latest**; download it from the [latest release](https://github.com/loooinfo/finallyshell/releases/latest).

Both platforms contain the READMEs, changelog and licenses. The Windows ZIP includes `BUILD_INFO.json`; the Mac DMG has a separate `.build-info.json` release asset. Both record source/upstream commits and file hashes. See [CHANGELOG.md](CHANGELOG.md) for the audit fixes and [development documentation](docs/en/development.md#releasing) for the release process.

Original project and attribution: [upstream repository](https://github.com/TooonyChen/finallyshell) · [LICENSE](LICENSE).
