# Finallyshell 自用分支 / Personal fork

[下载自用版 / Downloads](https://github.com/loooinfo/finallyshell/releases/latest) · [更新记录 / Changelog](CHANGELOG.md) · [简体中文](README.zh-CN.md)

## 简体中文

本仓库复刻自 [TooonyChen/finallyshell](https://github.com/TooonyChen/finallyshell)，是我们自用的 SSH 客户端分支。默认分支 `custom` 维护自用修改，`main` 跟踪上游。原项目及作者信息见上游仓库与 [LICENSE](LICENSE)。

以下差异以当前采用的上游提交 `4f21243`（正式版 `0.6.0` 之后）为基准：

| 标识 | 修订或新增内容 |
| --- | --- |
| **[新增]** | WebDAV 加密同步快捷命令及分组顺序，两台设备可共用命令配置。 |
| **[新增]** | Windows 管理员本地终端，支持 UAC、重连、单会话分屏和跨窗口移动。 |
| **[新增]** | 独立多会话分屏：2/4/6/8 格、布局旋转、拖放交换、放大和专注模式，保留各会话连接。 |
| **[新增]** | 分屏首次按机器名排列，全部已打开会话分页，常驻格号角标；命令可发给当前会话、当前页可见会话或全部页分屏会话。 |
| **[新增]** | 快捷命令分组拖动排序，支持前后插入、Esc 取消、边缘滚动，松手保存且重启保留。 |
| **[修订]** | 会话和连接列表失去焦点后仍保留选中底色。 |
| **[修订]** | 快捷命令同步失败及本地文件恢复时保留命令；修正管理员终端后台配色、禁用入口提示，以及窄分屏和大字体下的控件遮挡。 |
| **[修订]** | 自用版关闭自动更新，下载入口指向本仓库 Releases，手动升级。 |

每轮完成更新后可发布一个 Windows x64 便携版。版本号取「上游最新正式版、本仓库上一自用版」中的较高者，再加 `0.0.1`：上游 `0.6.0` → 首版 `0.6.1` → 本轮 `0.6.2`。版本偏移不能长期阻止上游升级，因此同时关闭自动更新。完整解压 ZIP，保留 `ghostty-vt.dll`，运行 `Finallyshell.exe`。

发布时先在 `CHANGELOG.md` 增加对应版本的中英文说明，再运行 Actions → **custom release**（分支选择 `custom`）；检查通过后自动构建、校验并发布 ZIP 和 SHA-256。

## English

This repository is our personal fork of [TooonyChen/finallyshell](https://github.com/TooonyChen/finallyshell), an SSH client. The default `custom` branch carries our changes; `main` tracks upstream. See upstream and [LICENSE](LICENSE) for the original project and attribution.

The differences below are relative to our current upstream base, commit `4f21243`, after stable release `0.6.0`:

| Label | Added or revised behavior |
| --- | --- |
| **[Added]** | Encrypted WebDAV synchronization of quick commands and group order between devices. |
| **[Added]** | Windows administrator local terminals with UAC, reconnect, per-session splits and moves between windows. |
| **[Added]** | Independent 2/4/6/8-cell session grids with rotation, drag swaps, enlargement and focus mode, preserving each connection. |
| **[Added]** | Initial grid ordering by machine name, pages for all open sessions and permanent cell numbers; command targets cover the current session, visible page or grid sessions on all pages. |
| **[Added]** | Drag quick-command groups before or after another group, cancel with Esc, scroll at list edges and persist the order on drop and across restarts. |
| **[Revised]** | Keep selected session and connection rows highlighted when the lists lose focus. |
| **[Revised]** | Preserve commands through sync failures and local file recovery; fix background administrator-terminal colors, disabled-entry tooltips and overlapping controls in narrow grids or with larger fonts. |
| **[Revised]** | Disable automatic updates in personal builds and link manual downloads to this repository’s Releases. |

Each completed update round can ship a Windows x64 portable release. Use the higher of the latest upstream stable version and our previous personal version, then add `0.0.1`: upstream `0.6.0` → first fork release `0.6.1` → this round `0.6.2`. A version offset cannot prevent upstream updates indefinitely, so automatic updates are also disabled. Extract the complete ZIP, keep `ghostty-vt.dll` beside `Finallyshell.exe` and run the executable.

To release, add the version’s English and Chinese notes to `CHANGELOG.md`, then run Actions → **custom release** on `custom`. After checks pass, it builds, validates and publishes the ZIP and SHA-256 checksum.
