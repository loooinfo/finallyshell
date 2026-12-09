<p align="center">
  <img src="resources/icon.png" width="72" height="72" alt="Finallyshell icon">
</p>

<h1 align="center">Finallyshell</h1>

<p align="center"><b>自用复刻分支 · Personal fork</b></p>

<p align="center">
  基于 <a href="https://github.com/TooonyChen/finallyshell">TooonyChen/finallyshell</a> 的个人自用 SSH 客户端分支。<br>
An SSH client fork of <a href="https://github.com/TooonyChen/finallyshell">TooonyChen/finallyshell</a>, maintained for personal use.
</p>

<p align="center">
  <a href="https://github.com/loooinfo/finallyshell/releases/latest"><img src="https://img.shields.io/github/v/release/loooinfo/finallyshell?label=release&amp;color=2563eb" alt="Latest personal release"></a>
  <a href="https://github.com/loooinfo/finallyshell/tree/custom"><img src="https://img.shields.io/badge/branch-custom-16a34a" alt="Default branch: custom"></a>
  <img src="https://img.shields.io/badge/updates-manual-64748b" alt="Manual updates">
</p>

<p align="center">
  <a href="https://github.com/loooinfo/finallyshell/releases/latest">下载 / Downloads</a> ·
  <a href="CHANGELOG.md">更新记录 / Changelog</a> ·
  <a href="https://github.com/TooonyChen/finallyshell">上游 / Upstream</a>
</p>

---

## 关于本仓库 · About

本仓库是 [TooonyChen/finallyshell](https://github.com/TooonyChen/finallyshell) 的 **个人自用复刻**，由 [loooinfo](https://github.com/loooinfo) 维护。

默认分支 `custom` 包含自用功能与修复；`main` 跟踪上游。

This fork of [TooonyChen/finallyshell](https://github.com/TooonyChen/finallyshell) is maintained by [loooinfo](https://github.com/loooinfo) for **personal use**.

The default `custom` branch contains additional features and fixes; `main` tracks upstream.

> **对比基准 / Comparison base:** 上游提交 [`4f21243`](https://github.com/TooonyChen/finallyshell/commit/4f21243e4ffb4325279dbd00790dd32429d2022d)，位于正式版 `0.6.0` 之后。
> Upstream commit `4f21243`, after stable release `0.6.0`.

> **差异核对 / Reviewed:** 2026-12-09。以下仅列出该上游基准尚未包含的新增与修订。
> Only additions and fixes absent from this upstream base are listed below.

## ✨ 新增功能 · Added

- **快捷命令同步 · Quick-command sync**<br>
  支持所有同步方式（GitHub Gist、WebDAV、S3 兼容存储），加密同步快捷命令及分组顺序。<br>
  Encrypted sync of quick commands and group order across all supported services: GitHub Gist, WebDAV and S3-compatible storage.

- **管理员终端 · Administrator terminals**<br>
  Windows 本地终端支持 UAC 提权、重连、单会话分屏和跨窗口移动。<br>
  Windows local terminals with UAC elevation, reconnect, per-session splits and moves between windows.

- **多会话分屏 · Session grids** · [PR #324](https://github.com/TooonyChen/finallyshell/pull/324)<br>
  2 / 4 / 6 / 8 格布局，支持旋转、拖放交换、放大和专注模式，保留各会话连接。<br>
  Independent 2 / 4 / 6 / 8-cell grids with rotation, drag swaps, enlargement and focus mode, preserving connections.

- **分屏分页与发送范围 · Grid pages and command scopes**<br>
  首次按机器名排列，全部已打开会话分页，常驻格号角标；支持当前会话、当前页可见会话和全部页分屏会话三种发送范围。<br>
  Initial ordering by machine name, pages for all open sessions, permanent cell numbers and command targets for the current session, visible page or all grid pages.

- **分组拖动排序 · Drag to reorder groups** · [PR #352](https://github.com/TooonyChen/finallyshell/pull/352)<br>
  快捷命令分组支持前后插入、Esc 取消和边缘滚动，松手保存，重启保留。<br>
  Drag quick-command groups before or after another group, cancel with Esc, scroll at list edges and preserve the order across restarts.

## 🔧 修订内容 · Revised

- **侧栏选中样式 · Sidebar selection** · [PR #341](https://github.com/TooonyChen/finallyshell/pull/341)<br>
  会话和连接列表失去焦点后，仍保留选中底色。<br>
  Selected session and connection rows stay highlighted when the lists lose focus.

- **自用功能修复 · Fixes for fork features**<br>
  同步失败或本地文件恢复时保留快捷命令；修正本分支管理员终端的后台配色与提权入口提示，以及多会话分屏在窄格子和大字体下的控件遮挡。<br>
  Preserve synced quick commands through failures and file recovery; fix colors and privilege-entry tooltips for this fork’s administrator terminals, and overlapping session-grid controls in narrow cells or with larger fonts.

- **手动更新 · Manual updates**<br>
  自用源码及发布包均关闭自动更新，下载入口统一指向本仓库 Releases。<br>
  Automatic updates are disabled in personal source builds and release packages; downloads point to this fork’s Releases.

## 下载与更新 · Downloads & updates

**Windows x64 便携版：** 从 [本仓库 Releases](https://github.com/loooinfo/finallyshell/releases/latest) 下载 ZIP，完整解压，保留 `ghostty-vt.dll`，运行 `Finallyshell.exe`。

**Windows x64 portable build:** Download the ZIP from [this fork’s Releases](https://github.com/loooinfo/finallyshell/releases/latest), extract it completely, keep `ghostty-vt.dll` beside `Finallyshell.exe` and run the executable.

本分支的发布版本取 **上游最新正式版** 与 **本分支上一发布版** 中的较高版本，再递增 **`0.0.1`**。

Release versions are set to the higher of **the latest upstream stable release** and **the previous release of this fork**, plus **`0.0.1`**.

> **版本示例 / Example:** 上游 / upstream `0.6.0` → 复刻 / fork `0.6.1` → `0.6.2`

本分支关闭自动更新，后续版本请从本仓库 Releases 手动下载。

Automatic updates are disabled. Download new versions manually from this fork’s Releases.

<details>
<summary><b>版本说明与校验 / Release notes & checksums</b></summary>

各版本的变更说明见 [更新记录](CHANGELOG.md) 与 [Releases](https://github.com/loooinfo/finallyshell/releases)。下载包附 SHA-256 校验文件，包内的 `BUILD_INFO.json` 记录源码提交和上游基准。

Version-specific changes are documented in the [changelog](CHANGELOG.md) and [Releases](https://github.com/loooinfo/finallyshell/releases). Each download includes a SHA-256 checksum; `BUILD_INFO.json` inside the package records the source commit and upstream base.

</details>

---

原项目与作者信息：[上游仓库](https://github.com/TooonyChen/finallyshell) · [许可证 / License](LICENSE)。
Original project and attribution: [upstream](https://github.com/TooonyChen/finallyshell) · [LICENSE](LICENSE).
