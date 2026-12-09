<p align="center">
  <img src="resources/icon.png" width="72" height="72" alt="Finallyshell icon">
</p>

<h1 align="center">Finallyshell</h1>

<p align="center"><b>自用复刻分支 · Personal fork</b></p>

<p align="center">
  基于 <a href="https://github.com/TooonyChen/finallyshell">TooonyChen/finallyshell</a>，为我们的日常 SSH 使用维护。<br>
Personal SSH client fork of <a href="https://github.com/TooonyChen/finallyshell">TooonyChen/finallyshell</a>.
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

这是我们的 **自用分支**。`custom` 是默认分支，维护自用修改；`main` 跟踪上游。

This is our **personal fork**. The default `custom` branch carries our changes; `main` tracks upstream.

> **对比基准 / Comparison base:** 上游提交 [`4f21243`](https://github.com/TooonyChen/finallyshell/commit/4f21243e4ffb4325279dbd00790dd32429d2022d)，位于正式版 `0.6.0` 之后。
> Upstream commit `4f21243`, after stable release `0.6.0`.

## ✨ 新增功能 · Added

- **快捷命令同步 · Quick-command sync**<br>
  通过 WebDAV 加密同步命令及分组顺序，供多台设备共用。<br>
  Encrypted WebDAV sync for commands and group order across devices.

- **管理员终端 · Administrator terminals**<br>
  Windows 本地终端支持 UAC 提权、重连、单会话分屏和跨窗口移动。<br>
  Windows local terminals with UAC elevation, reconnect, per-session splits and moves between windows.

- **多会话分屏 · Session grids**<br>
  2 / 4 / 6 / 8 格布局，支持旋转、拖放交换、放大和专注模式，保留各会话连接。<br>
  Independent 2 / 4 / 6 / 8-cell grids with rotation, drag swaps, enlargement and focus mode, preserving connections.

- **分屏分页与发送范围 · Grid pages and command scopes**<br>
  首次按机器名排列，全部已打开会话分页，常驻格号角标；支持当前会话、当前页可见会话和全部页分屏会话三种发送范围。<br>
  Initial ordering by machine name, pages for all open sessions, permanent cell numbers and command targets for the current session, visible page or all grid pages.

- **分组拖动排序 · Drag to reorder groups**<br>
  快捷命令分组支持前后插入、Esc 取消和边缘滚动，松手保存，重启保留。<br>
  Drag quick-command groups before or after another group, cancel with Esc, scroll at list edges and preserve the order across restarts.

## 🔧 修订内容 · Revised

- **侧栏选中样式 · Sidebar selection**<br>
  会话和连接列表失去焦点后，仍保留选中底色。<br>
  Selected session and connection rows stay highlighted when the lists lose focus.

- **恢复与界面修复 · Recovery and UI fixes**<br>
  同步失败或本地文件恢复时保留快捷命令；修正管理员终端后台配色、禁用入口提示，以及窄分屏和大字体下的控件遮挡。<br>
  Preserve commands through sync failures and file recovery; fix background administrator-terminal colors, disabled-entry tooltips and overlapping controls in narrow grids or with larger fonts.

- **手动更新 · Manual updates**<br>
  自用源码及发布包均关闭自动更新，下载入口统一指向本仓库 Releases。<br>
  Automatic updates are disabled in personal source builds and release packages; downloads point to this fork’s Releases.

## 下载与更新 · Downloads & updates

**Windows x64 便携版：** 从 [本仓库 Releases](https://github.com/loooinfo/finallyshell/releases/latest) 下载 ZIP，完整解压，保留 `ghostty-vt.dll`，运行 `Finallyshell.exe`。

**Windows x64 portable build:** Download the ZIP from [this fork’s Releases](https://github.com/loooinfo/finallyshell/releases/latest), extract it completely, keep `ghostty-vt.dll` beside `Finallyshell.exe` and run the executable.

每轮更新可发行一版。版本号取 **上游最新正式版** 与 **上一自用版** 中的较高者，再加 **`0.0.1`**。

Each completed update round can ship a release: take the higher of **upstream’s latest stable version** and **our previous personal version**, then add **`0.0.1`**.

> `0.6.0` 上游 / upstream → `0.6.1` 首版 / first fork release → `0.6.2` 本轮 / this round

自用版关闭自动更新，后续版本手动下载；版本号偏移本身不能长期阻止上游升级。

Personal builds use manual updates. A version offset alone cannot prevent upstream updates indefinitely.

<details>
<summary><b>发布流程 / Release process</b></summary>

1. 在 `CHANGELOG.md` 添加下一版本的中英文说明。
2. 打开 [Actions → custom release](https://github.com/loooinfo/finallyshell/actions/workflows/custom-release.yml)，选择 `custom` 分支运行。
3. 检查通过后，流程会构建并校验便携包，发布 ZIP 和 SHA-256，包内附源码构建信息。

Add bilingual notes for the next version to `CHANGELOG.md`, then run **custom release** on `custom`. After checks pass, the workflow builds, validates and publishes the ZIP and SHA-256 checksum, with source provenance inside the package.

</details>

---

原项目与作者信息：[上游仓库](https://github.com/TooonyChen/finallyshell) · [许可证 / License](LICENSE)。
Original project and attribution: [upstream](https://github.com/TooonyChen/finallyshell) · [LICENSE](LICENSE).
