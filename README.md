<p align="center"><img src="resources/icon.png" width="72" height="72" alt="Finallyshell icon"></p>
<h1 align="center">Finallyshell · 自用复刻</h1>
<p align="center">
  <a href="https://github.com/loooinfo/finallyshell/releases/tag/v0.6.3-custom.20270101.1"><img src="https://img.shields.io/github/v/release/loooinfo/finallyshell?label=Latest&amp;color=2563eb" alt="Latest personal release"></a>
  <a href="https://github.com/loooinfo/finallyshell/tree/custom"><img src="https://img.shields.io/badge/branch-custom-16a34a" alt="custom branch"></a>
  <img src="https://img.shields.io/badge/Windows-x64-64748b" alt="Windows x64">
  <img src="https://img.shields.io/badge/macOS-arm64-64748b" alt="macOS arm64">
  <img src="https://img.shields.io/badge/updates-manual-64748b" alt="Manual updates">
</p>

<p align="center"><a href="README.en.md">English</a> · <b>简体中文</b><br>
<a href="https://github.com/loooinfo/finallyshell/releases/tag/v0.6.3-custom.20270101.1">下载自用版</a> · <a href="CHANGELOG.md">更新记录</a> · <a href="docs/zh-CN/features.md">功能文档</a></p>

本仓库是 [TooonyChen/finallyshell](https://github.com/TooonyChen/finallyshell) 的个人自用 SSH 客户端复刻，由 [loooinfo](https://github.com/loooinfo) 维护。默认 `custom` 分支增加独立会话分屏、加密快捷命令同步、Windows 管理员终端及经过审计的修复；`main` 跟踪上游。

## 上游与自用版对照

**核对日期：2027-01-01**；对比上游 main [`faa4c56`](https://github.com/TooonyChen/finallyshell/commit/faa4c56a7093a84e829ae29599d466088aa128a6)。上游最新正式版是 **0.6.1**，最新已发布预览版是 **0.6.2-preview.2**。本复刻已包含该 main 提交，并保留以下增量。

| 能力 | 上游 main `faa4c56` | 自用 `custom` 分支 |
|---|---|---|
| 终端分屏 | 同一个 SSH 会话内打开多个 shell | 保留原有分屏；增加**不同服务器及本地独立会话的 2 / 4 / 6 / 8 格网格** |
| 分屏导航与命令范围 | 无独立会话网格 | 全部已打开会话分页、机器名排序、常驻格号、旋转、拖放交换、放大及专注模式；发送范围可选当前会话、当前页可见会话、全部页分屏会话（[PR #324](https://github.com/TooonyChen/finallyshell/pull/324)） |
| 快捷命令云同步 | 同步连接与设置，命令仅保存在本机 | 增加命令、分组及顺序的加密同步，支持 GitHub Gist、WebDAV 和 S3 兼容存储；同步失败及恢复时保留本地命令 |
| Windows 本地管理员终端 | 普通本地终端 | 增加 UAC 提权、重连、单会话分屏及跨窗口移动 |
| SSH 主机密钥变更 | 拒绝不匹配的密钥，无应用内替换流程 | 显示旧、新指纹及缓存路径，核验后仅替换对应主机记录；保留哈希主机名，拒绝检测到的外部文件修改（[PR #377](https://github.com/TooonyChen/finallyshell/pull/377)） |
| 更新与构建信息 | 上游自动更新渠道 | 本复刻手动下载；Windows ZIP 和 Mac DMG 附 SHA-256 及构建信息，发布前要求已包含最新上游 main |

## 多会话分屏：直观看区别

上游已经支持把一个 SSH 会话分成多个 shell。本复刻额外把**不同连接**放到同一个窗口：每格保留自己的终端和连接，当前格决定侧栏监控与文件面板对应的服务器。

| 上游：主窗口 | 自用版：四个独立会话 |
|---|---|
| ![上游主窗口](docs/screenshots/upstream-main-faa4c56-zh-CN.png) | ![四个独立会话分屏](docs/screenshots/session-grid-zh-CN.png) |

上游图片原样取自该提交的文档。复刻图片由当前代码的 UI 测试配演示终端数据生成，展示实际控件与布局。

**会话多于格子时自动分页：** 翻页不重新连接。下图为八个会话、四格布局的第 2 页，并显示常驻格号角标。

![多会话分屏分页](docs/screenshots/session-grid-pages-zh-CN.png)

<details>
<summary>查看八格专注模式与明确的命令发送范围</summary>

![八格专注模式](docs/screenshots/session-grid-focus-zh-CN.png)

![当前会话、当前页或全部页](docs/screenshots/session-grid-command-scopes-zh-CN.png)

</details>

## 仅显示名称与主机密钥重新核验

在命令工具栏勾选**仅显示名称**，隐藏正文预览和行数。完整命令仍用于悬停提示、搜索、编辑与发送。此功能已通过 PR #378 合入上游，同时保留默认显示方式。选项保存在本机，对独立面板窗口生效；保存失败会恢复原显示并提示错误。

![快捷命令仅显示名称](docs/screenshots/quick-command-names-only-zh-CN.png)

服务器重装或密钥变更后，先对比旧、新指纹并核验新密钥，再确认替换。拒绝或 Esc 保留缓存；Windows 默认路径为 `%APPDATA%\finallyshell\known_hosts`。刷新保留哈希主机名，在替换前检查同一份文件快照，旧指纹列表限制滚动高度，确保按钮可见。已协调 #360 / #361 的重协商修复，已信任密钥不会重复弹窗。

![SSH 主机密钥重新核验](docs/screenshots/host-key-changed-zh-Hans.png)

## 已同步的上游更新

已包含上游 main `faa4c56`：MyGo 1.0、终端选中文本旁的复制/粘贴/查找工具栏（#388）、唯一连接和文件夹 ID（#363）、活跃下载的保活修复（#364）及编辑器换行状态性能改进（#366）。“仅显示名称”（#378，含保存失败恢复）和已信任主机密钥的重协商修复（#361）已由上游合并，不再计入本复刻独有功能。

此前已同步的分组拖动排序（#352）、侧栏选中样式（#341）、光标样式（#349）、终端/SFTP 目录跟随（#350）、原生删除菜单（#344）及文件冲突处理（#354）继续保留。自用快捷命令同步的剩余增量包括同步分组顺序。

## 下载与更新

**Windows x64 自用版 `0.6.3-custom.20270101.1`：** [下载 ZIP](https://github.com/loooinfo/finallyshell/releases/download/v0.6.3-custom.20270101.1/finallyshell-0.6.3-custom.20270101.1-windows-amd64.zip) · [发行说明与校验文件](https://github.com/loooinfo/finallyshell/releases/tag/v0.6.3-custom.20270101.1)。

完整解压 ZIP，保留 `Finallyshell.exe` 旁的 `ghostty-vt.dll`，运行 EXE。自用版关闭自动更新，后续版本从本仓库手动下载。

**macOS Apple Silicon（arm64）自用版 `0.6.3-custom.20270101.1`：** [下载 DMG](https://github.com/loooinfo/finallyshell/releases/download/v0.6.3-custom.20270101.1/finallyshell-0.6.3-custom.20270101.1-arm64.dmg)。打开 DMG，将 `Finallyshell.app` 拖入 Applications，再启动应用。

arm64 DMG 在 Intel runner 上交叉构建，已校验架构、签名和内容，并验证同一源码 Intel 应用的启动；arm64 启动未直接测试。Mac 版采用 ad hoc 签名，未经过 Apple 公证。首次启动被拦截时，在“系统设置 → 隐私与安全性”中选择“仍要打开”。

基础号固定为上游最新已发布基础版本（含预览版）加 **0.0.1**：`0.6.2-preview.2` → **0.6.3**。自用修订仅递增 `-custom.YYYYMMDD.N` 后缀。每次发布的最后一个自用版都会设为 GitHub **Latest**，可从[最新发行版](https://github.com/loooinfo/finallyshell/releases/latest)下载。

两个平台均包含两份 README、更新记录及许可证。Windows ZIP 内的 `BUILD_INFO.json` 和 Mac DMG 旁的 `.build-info.json` 附件记录源码、上游提交和文件校验值。审计修复见 [CHANGELOG.md](CHANGELOG.md)，发布流程见[开发文档](docs/zh-CN/development.md#发布)。

原项目与作者信息：[上游仓库](https://github.com/TooonyChen/finallyshell) · [LICENSE](LICENSE)。
