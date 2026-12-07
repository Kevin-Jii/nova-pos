---
title: 对象存储与云打印机
description: RustFS 对象存储与芯烨云打印机的配置变量、代码位置、接口与验证方法。
---

> 2026-12-06 接入。两套实现均从内部项目 tower-go 直接移植（RustFS 服务与 `pkg/xpyun` SDK），只做了日志与包路径适配，业务逻辑保持一致。配置只走环境变量，**真实凭据禁止写进仓库**（包括 `.env.example`），只保存在未纳入 Git 的 `.env` / `.env.rustfs` 或部署环境的密钥注入中。

## 1. RustFS 对象存储（S3 兼容）

服务器端 RustFS 由运维自行部署，Nova POS 只做客户端接入。启动时若 `RUSTFS_ENABLED=true`，API 会创建客户端并确认主 bucket 与通知 bucket 存在（不存在自动创建）；初始化失败只记录警告、不阻断收银主流程，对象存储接口以未启用状态响应。

### 配置变量

| 变量 | 必填 | 说明 |
| --- | --- | --- |
| `RUSTFS_ENABLED` | 是 | `true` 才启用对象存储 |
| `RUSTFS_ENDPOINT` | 是 | SDK 连接地址，`IP:端口`，不带协议头，如 `47.120.27.64:9000` |
| `RUSTFS_PUBLIC_BASE_URL` | 否 | 对外访问根 URL（不含 bucket），公开链接拼为 `{base}/{bucket}/{object}`；为空时回退为 `http(s)://{endpoint}` |
| `RUSTFS_ACCESS_KEY` | 是 | RustFS 访问密钥，仅保存在 `.env.rustfs` 或部署密钥中 |
| `RUSTFS_SECRET_KEY` | 是 | RustFS 私密密钥，同上 |
| `RUSTFS_BUCKET` | 是 | 主 bucket，当前为 `images`（商品图等） |
| `RUSTFS_NOTIFY_BUCKET` | 否 | 通知图片专用 bucket，当前为 `notify` |
| `RUSTFS_USE_SSL` | 是 | SDK 连接 Endpoint 是否使用 HTTPS，当前内网直连为 `false` |

本地开发把上述变量写在 `apps/api-server/.env.rustfs`（已加入 `.gitignore`，启动时在 `.env` 之后加载）；模板见同目录 `.env.rustfs.example`。生产部署由部署环境注入同名变量，不落文件。

### 代码位置

| 内容 | 路径 |
| --- | --- |
| 配置结构与加载 | `apps/api-server/internal/bootstrap/integrations.go` 的 `RustFSConfig` / `LoadRustFSConfig` |
| 存储服务（移植自 tower-go `service/minio.go`） | `apps/api-server/internal/service/storage/rustfs.go` |
| 预签名上传补充 | `apps/api-server/internal/service/storage/presign.go` |
| 启动接线 | `apps/api-server/internal/cmd/cmd.go` |
| 接口定义与实现 | `apps/api-server/api/storage/`、`apps/api-server/internal/controller/storage/` |

存储服务能力：普通上传、通知 bucket 上传、multipart 直传文件、分片上传（初始化/上传分片/合并/取消/查询）、对象状态查询、预签名下载、删除、列表、公开 URL 生成。依赖为 `github.com/minio/minio-go/v7`。

### 对外接口（均需登录）

| 方法与路径 | 用途 |
| --- | --- |
| `GET /nova/pos/v1/storage/health` | 连通性检查：列主 bucket 根目录，返回对象数 |
| `POST /nova/pos/v1/storage/presign-upload` | 申请预签名上传 URL，客户端直传 RustFS，响应同时给公开 URL |
| `DELETE /nova/pos/v1/storage/object` | 删除主 bucket 中指定对象 |

## 2. 芯烨云打印机

芯烨云是全局账号级配置：一组开发者账号（user / userKey）下可管理多台打印机。门店与打印机的绑定在收银端后台「打印机配置」页维护（迁移 00037）：添加打印机时同步在芯烨云账号下绑定（SN 在租户内唯一），删除时同步解绑；页面还提供实时在线状态、测试打印与门店级自动打印开关。自动打印触发已接入订单流程：订单确认（含顾客扫码单自动确认、收银台确认与桌台结账确认）后向用途为后厨的启用打印机出后厨单；现金收款登记成功、微信支付结算入账（回调或查单补偿）后向用途为前台的启用打印机出结账小票。触发在旁路异步执行，打印失败只记日志不回滚订单/支付；小票数据由打印机服务按订单号自查订单、明细与已付金额生成（`internal/service/printer/order_ticket.go`）。未配置 `XPYUN_USER` 时打印机客户端不初始化：状态接口返回未配置错误，配置页仍可查看/维护本地记录，但绑定与打印类操作不可用。

### 配置变量

| 变量 | 必填 | 说明 |
| --- | --- | --- |
| `XPYUN_USER` | 是 | 芯烨云开发者账号（注册邮箱） |
| `XPYUN_USER_KEY` | 是 | 开发者密钥，在芯烨云后台获取；仅保存在 `.env` 或部署密钥中，禁止写进仓库 |
| `XPYUN_BASE_URL` | 否 | API 地址，默认 `https://open.xpyun.net/api/openapi` |

### 代码位置

| 内容 | 路径 |
| --- | --- |
| 配置结构与加载 | `apps/api-server/internal/bootstrap/integrations.go` 的 `XpyunConfig` / `LoadXpyunConfig` |
| SDK（整包移植自 tower-go `pkg/xpyun`） | `apps/api-server/internal/pkg/xpyun/`（Client、model、service、util、formatter） |
| 启动接线 | `apps/api-server/internal/cmd/cmd.go` |
| 接口定义与实现 | `apps/api-server/api/printer/`、`apps/api-server/internal/controller/printer/` |
| 门店打印机配置服务 | `apps/api-server/internal/service/printer/`（表 `store_printers` / `store_print_settings`，迁移 00037） |
| 收银端维护页面 | `apps/cashier-desktop/frontend/src/components/AdminPrinters.vue`（后台菜单「打印机」，route `printers`） |

SDK 能力：添加/删除/更新打印机、打印小票、打印标签、POS 指令、钱箱控制、清空队列、查询打印订单状态与统计、查询打印机状态、金额语音播报、自定义语音、上传/删除 LOGO、58mm 与 80mm 菜品行格式化（formatter）。

### 对外接口（需登录）

| 方法与路径 | 用途 |
| --- | --- |
| `GET /nova/pos/v1/printer/status?sn={SN}` | 查询打印机状态：0-离线，1-在线正常，2-在线异常 |
| `GET /nova/pos/v1/stores/{storeId}/printers` | 门店打印机列表（含实时在线状态）+ 打印设置，权限 `printer.read` |
| `POST /nova/pos/v1/stores/{storeId}/printers` | 添加打印机并绑定芯烨云账号，权限 `printer.manage` |
| `PUT /nova/pos/v1/stores/{storeId}/printers/{printerId}` | 编辑名称/用途/份数/启停（改名同步芯烨云） |
| `DELETE /nova/pos/v1/stores/{storeId}/printers/{printerId}` | 删除打印机并解绑芯烨云账号 |
| `POST /nova/pos/v1/stores/{storeId}/printers/{printerId}/test-print` | 发送测试小票 |
| `PUT /nova/pos/v1/stores/{storeId}/print-settings` | 保存门店自动打印开关 |

## 3. 验证方法

1. 在 `apps/api-server` 目录执行 `go mod tidy` 补齐 minio-go 依赖，再启动 API，日志应出现 RustFS 初始化成功。
2. 带登录 token 调用 `GET /nova/pos/v1/storage/health`，能返回主 bucket 对象数即说明 Endpoint 与凭据可用。
3. 调用 `POST /nova/pos/v1/storage/presign-upload` 取得上传 URL，用 PUT 直传一个文件后访问返回的 `publicUrl`，能打开即公开域名配置正确。
4. 配置 `XPYUN_USER / XPYUN_USER_KEY` 后重启，调用 `GET /nova/pos/v1/printer/status?sn={一台已添加的打印机 SN}`，返回状态值即通。
