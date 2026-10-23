# 云端 API 的 Apollo 配置中心

`apps/api-server` 默认从 Apollo 加载配置，使用与 GoFrame 核心一致的官方 `github.com/gogf/gf/contrib/config/apollo/v2 v2.7.1` 适配器。`main.go` 在执行 HTTP 启动命令前调用 `bootstrap.InitConfig`，将 Apollo 适配器设置到 `g.Cfg()`；框架及业务仍通过 `g.Cfg().Get(ctx, "key")` 访问配置。

## Apollo 端准备

1. 准备可访问的 Apollo Meta/Config Service。Portal 是管理页面，不能代替配置服务地址。
2. 创建应用 `nova-pos-api`、集群 `default`、properties 类型命名空间 `application`。
3. 导入 `apps/api-server/manifest/config/apollo.properties.example` 中的配置，按环境设置数据库连接，然后**发布**。
4. 如启用应用访问控制，为该应用创建访问密钥，通过环境变量注入。

使用 properties 中的点分键，例如 `server.address`、`logger.level`、`database.default.link`，适配器会转换成 GoFrame 所需的嵌套结构。目前仅支持单个 properties 命名空间，不使用 YAML namespace 的 content 字段。

## 启动

```bash
cd apps/api-server
export CONFIG_PROVIDER=apollo
export APOLLO_APP_ID=nova-pos-api
export APOLLO_META_ADDR=http://127.0.0.1:8080
export APOLLO_CLUSTER=default
export APOLLO_NAMESPACE=application
# 启用访问控制时另行注入 APOLLO_ACCESS_KEY
go run main.go
```

变量模板位于 `.env.example`。应用不会自动加载 `.env`，由 shell、容器或部署平台注入变量。不同环境通过各自的 Meta Service 地址选择，集群通过 `APOLLO_CLUSTER` 选择。Apollo 服务端的部署不包含在本次客户端接入中。

默认必须成功获取远端配置，且包含 `server.address`，否则终止启动。单次同步请求超时为 5 秒；SDK 内部存在重试，整体启动时间可能更长。关闭磁盘备份，不在连接失败时自动降级到旧文件或默认数据库。本地开发需要文件配置时显式启动：

```bash
CONFIG_PROVIDER=file go run main.go
```

文件模式沿用 GoFrame 的 `manifest/config/config.yaml`；文件不参与 Apollo 模式的业务配置合并。

## 更新生效范围

开启官方适配器的 `Watch`。配置发布后，适配器会更新内存中的值；发布、回滚和重连应在接入实际 Apollo 环境后验证。该版本适配器会重建配置快照，建议一次发布完整的应用配置，修改后验证关键配置仍然存在。

框架组件在初始化时读取配置；修改监听地址、数据库连接池参数、日志初始化参数后应重启服务。配置中心更新不等于这些组件会自动重建。后续业务开关可在请求时读取，但需针对具体功能验证刷新行为。

## 验证

`go test ./internal/bootstrap` 使用模拟 Apollo HTTP 服务验证服务发现、配置拉取和点分键读取，也验证缺少连接参数时失败、显式文件模式保持原适配器。未配置真实 Apollo 地址，因此尚未验证实际集群连接、访问密钥及发布通知。
