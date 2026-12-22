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
  <a href="https://github.com/loooinfo/finallyshell/releases/tag/v0.6.2-custom.20261222.1">预览版下载 / Preview downloads</a> ·
  <a href="CHANGELOG.md">更新记录 / Changelog</a> ·
  <a href="https://github.com/TooonyChen/finallyshell">上游 / Upstream</a>
</p>

---

## 关于本仓库 · About

本仓库是 [TooonyChen/finallyshell](https://github.com/TooonyChen/finallyshell) 的 **个人自用复刻**。

默认分支 `custom` 包含自用功能与修复；`main` 跟踪上游。

This fork of [TooonyChen/finallyshell](https://github.com/TooonyChen/finallyshell) is maintained by [loooinfo](https://github.com/loooinfo) for **personal use**.

The default `custom` branch contains additional features and fixes; `main` tracks upstream.

> **对比基准 / Comparison base:** 上游提交 [`30f3ebf`](https://github.com/TooonyChen/finallyshell/commit/30f3ebf6bfa0360f00aa3d30e922036182a941c5)，位于正式版 `0.6.0` 之后。
> Upstream commit `30f3ebf`, after stable release `0.6.0`.

> **差异核对 / Reviewed:** 2026-12-22。以下仅列出该上游基准尚未包含的新增与修订。
> Only additions and fixes absent from this upstream base are listed below.

## ✨ 新增功能 · Added

- **快捷命令仅显示名称 · Names-only quick commands** · [议题 #258](https://github.com/TooonyChen/finallyshell/issues/258)<br>
  在“命令”工具栏勾选“仅显示名称”，隐藏正文预览与行数；默认关闭，悬停显示完整命令，搜索和发送保持完整正文。选项保存在本机并应用到各面板窗口。<br>
  Enable **Names only** in the Commands toolbar to hide inline previews and line counts. Off by default; tooltips, search and sending keep the full command. Saved locally and applied across panel windows.

- **快捷命令同步 · Quick-command sync**<br>
  支持所有同步方式（GitHub Gist、WebDAV、S3 兼容存储），加密同步快捷命令及分组顺序；同步失败或本地文件恢复时保留命令。<br>
  Encrypted sync of quick commands and group order across all supported services: GitHub Gist, WebDAV and S3-compatible storage. Preserves commands through sync failures and local file recovery.

- **管理员终端 · Administrator terminals**<br>
  Windows 本地终端支持 UAC 提权、重连、单会话分屏和跨窗口移动，并修正后台配色与提权入口提示。<br>
  Windows local terminals with UAC elevation, reconnect, per-session splits and moves between windows, including fixes for background colors and privilege-entry tooltips.

- **多会话分屏 · Session grids** · [PR #324](https://github.com/TooonyChen/finallyshell/pull/324)<br>
  2 / 4 / 6 / 8 格布局，支持旋转、拖放交换、放大和专注模式，保留各会话连接。<br>
  包含按机器名排序、全部已打开会话分页和常驻格号角标；命令可发送给当前会话、当前页可见会话或全部页分屏会话。适配窄格子和较大字体，避免控件遮挡。<br>
  Independent 2 / 4 / 6 / 8-cell grids with rotation, drag swaps, enlargement and focus mode, preserving connections.<br>
  Includes ordering by machine name, pages for all open sessions, permanent cell numbers and command scopes for the current session, visible page or all grid pages. Controls avoid overlap in narrow cells and with larger fonts.


## 🔧 修订内容 · Revised

- **SSH 主机密钥重新核验 · Re-verify SSH host keys** · [议题 #373](https://github.com/TooonyChen/finallyshell/issues/373)<br>
  服务器重装或密钥变更后，弹窗显示旧、新指纹和缓存文件路径；核验并确认后仅替换该主机的旧记录，拒绝或 Esc 保留原记录；同一密钥在 SSH 重协商时不会重复弹窗（#360 / #361）。Windows 默认缓存为 `%APPDATA%\finallyshell\known_hosts`。<br>
  After a server reinstall or key rotation, compare saved and new fingerprints and verify the new key before replacing that host's cached key. Reject or Esc preserves the saved key; the dialog shows the cache path. Trusted keys are reused during SSH rekeying (#360 / #361).


- **手动更新 · Manual updates**<br>
  自用源码及发布包均关闭自动更新，下载入口统一指向本仓库 Releases。<br>
  Automatic updates are disabled in personal source builds and release packages; downloads point to this fork’s Releases.

## 已同步的上游更新 · Included upstream updates

已合入上游 `30f3ebf`，包括快捷命令分组拖动排序（#352）、侧栏选中样式（#341）、终端光标样式（#349）、终端与 SFTP 目录同步（#350）、原生 SFTP 删除菜单（#344）及文件冲突时合并、替换或跳过（#354）。

Includes upstream through `30f3ebf`: quick-command group ordering, sidebar selection colors, cursor styles, SFTP directory following, native delete menus and merge/replace/skip choices for file conflicts.

![快捷命令仅显示名称](docs/screenshots/quick-command-names-only-zh-CN.png)

![SSH 主机密钥重新核验](docs/screenshots/host-key-changed-en.png)

## 下载与更新 · Downloads & updates

**Windows x64 自用预览版 `0.6.2-custom.20261222.1`：** 从 [本次预览版](https://github.com/loooinfo/finallyshell/releases/tag/v0.6.2-custom.20261222.1) 下载 ZIP，完整解压，保留 `ghostty-vt.dll`，运行 `Finallyshell.exe`。

**Windows x64 personal preview `0.6.2-custom.20261222.1`:** Download the ZIP from [this preview](https://github.com/loooinfo/finallyshell/releases/tag/v0.6.2-custom.20261222.1), extract it completely, keep `ghostty-vt.dll` beside `Finallyshell.exe` and run the executable.

本分支基础版本始终为 **上游最新已发布版本（包含预览版）的基础号 + `0.0.1`**。同一基础版本的自用修订使用 `-custom.YYYYMMDD.N` 后缀，不重复递增基础号。

The base version is always **the latest published upstream version (including previews), without its suffix, plus `0.0.1`**. Personal revisions use `-custom.YYYYMMDD.N` and keep that base version.

> **版本示例 / Example:** 上游 / upstream `0.6.1-preview.7` → 自用 / fork `0.6.2-custom.20261222.1`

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
