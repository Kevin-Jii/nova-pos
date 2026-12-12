---
title: 打包与版本发布
description: 桌面端版本号、打包脚本、平台超管上传发布与收银台在线更新的完整流程。
---

桌面端（收银台）有独立版本号，发布走「打包 → 平台超管上传 → 在线收银台收到更新提示 → 下载安装」的闭环，更新包存放在自有文件服务（RustFS），不依赖外部托管。

## 版本号规则

- 桌面端内置版本号 `AppVersion`，开发构建默认 `0.1.0`，界面右下角常显 `Nova POS v<版本号>`。
- 正式版本号由**后端自动生成**：在最新发布版本上补丁号 +1（`0.1.1 → 0.1.2 → …`），首发为 `0.1.1`。发布时不需要、也不能手填版本号。
- 打包时必须把同一版本号注入二进制，否则装好的收银台版本与发布记录对不上、更新比对失效。打包脚本会自动对齐，见下。

## 打包

在 `apps/cashier-desktop` 下执行：

```bash
./build-release.sh          # 自动取服务器最新版本 +1 作为本次版本号
./build-release.sh 0.2.0    # 手动指定（须与发布时后端生成的一致）
API_BASE=https://tower.usove.online ./build-release.sh
```

脚本做三件事：

1. 查询服务器 `GET /nova/pos/v1/system/version` 的 `desktopLatestVersion`，补丁号 +1 得到本次版本号（无发布记录时为 `0.1.1`）。
2. 以 `APP_VERSION=<版本号>` 环境变量打包；`build/darwin/Taskfile.yml` 与 `build/windows/Taskfile.yml` 的 ldflags 已包含 `-X main.AppVersion=...`，版本号随之注入二进制（未传时默认 `0.1.0`）。
3. macOS 上执行 `wails3 task darwin:package:dmg`，产物 `.dmg` 在 `bin/` 下，脚本结束时打印更新包路径。

注意：

- 打包与发布要连着做。脚本算出的版本号以打包时刻的最新发布为准；若打包后别人先发布了一版，后端生成的版本号会比包内版本高一号，需要重新打包。
- `.dmg` 未签名/未公证时，其他 Mac 打开会被 Gatekeeper 拦截（右键 → 打开可绕过）。正式对外分发前需补签名与公证。

## 发布（平台超管）

1. 用**平台超级管理员**账号登录收银台，进入侧栏「版本发布」。
2. 在「版本说明」里写更新内容，支持 Markdown（标题、列表、粗体、行内代码、链接），右侧实时预览；这段内容会原样显示在收银台的更新弹窗里。
3. 点「选择更新包并发布」，在系统文件框里选打包产物。更新包经预签名地址直传文件服务（`releases/desktop/` 前缀），不经过 API 转发。
4. 发布成功后版本号自动生成并出现在发布历史中；服务端立即经订阅推送广播全部在线收银台，**不需要重启服务**。

发布记录存 `app_releases` 表（迁移 `00049`）；`GET /system/version` 与 SSE 握手事件 `system_hello` 下发的最新版本以最新发布记录为准，`.env` 的 `NOVA_DESKTOP_LATEST_VERSION` / `NOVA_DESKTOP_DOWNLOAD_URL` / `NOVA_DESKTOP_RELEASE_NOTES` 仅在无发布记录时回退，一般不用维护。

## 收银台在线更新

- 在线收银台收到发布广播后自动查最新版本，与本机版本比对，有新版即弹全局弹窗「发现新版本 vX」并渲染 Markdown 说明；离线或后启动的收银台在启动检查与 SSE 握手时同样会拿到。
- 点「立即更新」把更新包下载到 `~/Downloads` 并显示保存路径；关闭收银台后运行安装包完成升级。下载只接受 HTTPS 地址。
- 服务端重启（部署新后端）时，桌面端重连 SSE 发现启动标识变化，会弹全局弹窗「系统有更新，请重新登录」，确认后退出到登录页。

## 相关接口

| 接口 | 说明 |
| --- | --- |
| `GET /nova/pos/v1/system/version` | 公开：服务版本、启动标识、桌面最新版本与下载地址 |
| `POST /nova/pos/v1/platform/app-releases/presign` | 平台超管：申请更新包直传文件服务的预签名地址 |
| `POST /nova/pos/v1/platform/app-releases` | 平台超管：发布新版本（版本号自动生成）并广播 |
| `GET /nova/pos/v1/platform/app-releases` | 平台超管：发布历史 |
