# 云端数据库开发

第一阶段云端数据库使用 MySQL 8，桌面本地数据库后续使用 SQLite。迁移文件是云端表结构的唯一手写来源；`internal/dao`、`internal/model/do`、`internal/model/entity` 由 GoFrame CLI 从数据库生成，不手写修改。

## 初始化

```bash
mysql -uroot -p -e 'CREATE DATABASE nova_pos CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci'
cd apps/api-server
export NOVA_POS_DATABASE_DSN='root:密码@tcp(127.0.0.1:3306)/nova_pos?parseTime=true&loc=Local&charset=utf8mb4'
make migrate-up
make migrate-status
```

DSN 只通过环境变量、部署密钥或 Apollo 注入，不提交真实密码。迁移命令使用标准 `go-sql-driver/mysql` DSN，不带 GoFrame 的 `mysql:` 前缀。API 进程启动时也优先使用 `NOVA_POS_DATABASE_DSN` 覆盖 GoFrame 数据库配置，因此迁移与运行时可以安全复用同一个环境变量。

常用命令：

```bash
make migrate-up      # 升级到最新版本
make migrate-down    # 仅回滚一个版本，生产环境需变更审批
make migrate-status  # 查看迁移状态
make verify          # 测试、vet 和构建

# 使用已迁移的隔离测试库验证 MySQL Repository
NOVA_POS_TEST_DATABASE_DSN="$NOVA_POS_DATABASE_DSN" make test-integration
```

## DAO 生成

数据库迁移成功后，从 `apps/api-server` 执行：

```bash
# 不要把带密码的命令保存进 shell history 或仓库。
gf gen dao -l 'mysql:USER:PASSWORD@tcp(HOST:3306)/nova_pos'
```

生成结果必须和迁移后的数据库一致。生产数据库不用于代码生成，应使用本地或隔离的开发数据库。当前身份权限、菜单、桌台与订单表对应的 DAO/DO/entity 均已由 GoFrame CLI 从本地 MySQL 8.4 迁移结果生成；这些生成文件不得手写修改。

迁移 `00004_dining_ordering.sql` 建立区域、桌台、就餐会话、订单、订单明细、退菜事实、订单事件与通用幂等请求共 8 张表。真实迁移验证必须在隔离库执行 Up/Down/Up 后再升级开发库，因为 MySQL DDL 失败时不会完整事务回滚。项目依赖 MySQL 8.0.16+ 对 `CHECK` 约束的实际执行；当前验证版本为 MySQL 8.4。

`dining_sessions.active_table_id` 是用于保证同桌仅一个 open session 的生成列。GoFrame 会把它生成为普通字段，后续 Repository 写入 `dining_sessions` 时必须使用明确字段列表并排除该列，不可直接把完整 entity/DO 当作插入数据。

## 安全提醒

项目早期的 `hack/config.yaml` 曾包含硬编码的远程数据库凭据，现已移除。该密码应视为已经泄露，由数据库管理员立即轮换，并检查访问日志及账号权限。模板中的 `CHANGE_ME` 不能用于任何真实环境。
