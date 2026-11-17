# Nova POS 平台超级管理员

用户明确要求：超级管理员是全局平台账号，不绑定任何 tenant；可以管理所有租户及其员工账号，也可以查看和操作所有租户的商品、订单、财务业务数据。需要将此前错误的租户内置 super_admin 方案改为真实平台级身份和受控跨租户授权。

## 硬约束
- 保留工作树中此前中文化及其他用户改动；不执行 git reset/checkout，不覆盖不相关 dirty changes。
- 不连接本地/远程数据库，不运行 migration、不执行 SQL 写入。可写迁移文件、SQL 脚本和测试代码；integration tests 若依赖 DSN 会 skip，禁止设置 DSN。
- bcrypt 沿用 `identity.HashPassword`（10-72 字节/cost12）；用户自行执行的 bootstrap SQL 需安全且独立于租户角色。
- 原有普通租户 token 的 tenant_id 必须仍由已认证记录/可信声明决定，绝不接受客户端把 tenantId 当作授权依据。
- 所有平台操作必须独立平台认证，审计与业务 Actor/FK 的身份语义须明确；不可伪造平台用户为某租户用户。

## 先调查并形成实现方案
- `AccessClaims` 当前强制 tenant_id；auth sessions 也强制 tenant_id/user_id FK 到租户 users。
- 所有 catalog/dining/order/finance 服务从 claims 派生 Actor{TenantID,UserID,StoreID}，Repository 将目标 tenant_id 作为所有查询前缀。已有 admin API 是租户用户管理。
- migrations 中大量业务表的 audit actor 字段有 FK `(tenant_id, actor_user_id) -> users(tenant_id,id)`；平台操作直接写入会违反外键。
- 当前旧 `scripts/create-super-admin.sql` 是错误的 tenant-scoped 导入方案。应替换成平台账号表/会话、平台登录/令牌、平台 API、全租户数据边界与审计方案，或根据风险先明确必要分期。

## Goals
1. 先列清完整系统改造面：平台账号/会话 schema、token claims + middleware、身份登录/刷新/撤销、权限隔离、tenant directory、租户员工管理、跨租户业务 API、审计 actor 及 FK、desktop UI/桥接、OpenAPI、bootstrap SQL。
2. 采用 fail-closed 结构：平台身份不能通过普通租户 API；租户用户不能通过平台 API。跨租户请求必须显式 targetTenantId，经平台 token 校验后由服务端注入 Actor，不能从普通租户 token 或 body 伪造。
3. 不把普通租户超级管理员从所有员工列表永远过滤，除非用户原始“超级管理员不要显示”指全局平台账号；区分 platform_admin 表和 tenants.users 角色定义。
4. 审计应支持 platform actor 而不伪造某租户用户 ID；业务记录仍归属 target tenant。需要新迁移调整相关 audit FK/actor 结构，或提供可验证的专用审计映射。
5. 生成正确的手工平台管理员 bootstrap SQL，仅插入 platform_admin identity（tenant_id NULL/无 tenant FK）、无租户角色/门店；bcrypt hash 由现有 hash-password 工具生成。不要自动执行。
6. 补测试证明普通/平台 token 互斥、target tenant 由服务端明确绑定、tenant isolation、platform cross-tenant operations 与审计正确。
7. 若全量跨租户业务 API 一次无法安全完成，明确建立不可绕过的阶段边界：至少先完成平台身份、租户目录、员工管理等可验收切片，并说明剩余业务 API 阶段；不能声称用户要求全量完成。

## Architecture Decision
- Platform admins will be stored separately from tenant `users`, with separate sessions and JWT audience/type. The ordinary tenant API continues requiring tenant claims; platform endpoints use platform middleware only.
- Platform requests name a target tenant in a route/header, which platform middleware validates against the enabled tenant directory and puts in a distinct trusted context. Domain services receive a server-created tenant actor and platform actor identity separately.
- Existing business rows often require tenant users in actor foreign keys (`created_by`, `approved_by`, etc.). Do not impersonate a tenant user. Platform mutation support requires a migration introducing nullable tenant actor + platform actor audit identity, with constraints adjusted per domain. Queries/read operations can be wrapped with target tenant without modifying the stored row actor.
- Full scope includes tenants, tenant employees, catalog, dining, orders, and finance. Delivery must either cover all six domains or explicitly report which are not complete.

## Checklist
- [x] 盘点 schema/接口/业务 Actor/FK 并写出方案与风险边界
- [x] 实现平台管理员独立 schema/migration 与 token/session/auth
- [x] 平台登录和跨租户租户/员工管理 API
- [ ] 平台数据访问封装：target tenant 服务端绑定已完成；业务 API 逐域覆盖商品、堂食、订单、财务待续
- [ ] 平台操作审计身份模型和数据库迁移（platform_audit_events 与员工写事务已完成；业务域 actor schema 待续）
- [ ] 前端/desktop 区分平台管理界面与租户收银/管理界面
- [x] 替换旧 tenant superadmin SQL 为平台级 bootstrap SQL + bcrypt 工具说明
- [ ] 单元/HTTP/静态检查；运行 Go test/vet、前端 build，确保不访问 DB
- [ ] 更新 notebook 并总结完整完成范围、未完成边界和迁移上线要求

## Iteration 5 Progress
- Catalog `Actor` 新增显式 `PlatformAdminID`；授权逻辑要求 tenant user 与 platform admin 身份严格二选一。合法平台 actor 可复用 tenant-scoped repository，但仍强制可信 TenantID、StoreID 与目标 store 一致，且不会调用租户用户授权提供器。
- 平台 `PermissionPublish` 在 service 层额外 fail-closed：即使绕过 HTTP 路由也返回 forbidden，避免在 publisher actor migration 前把 platform ID 写入 `store_menu_publications.published_by` 的 tenant-user FK。单测覆盖合法平台 bypass、缺失/混合/非法 actor、store mismatch 和 publish 禁用。
- `PlatformManagementService.ResolveActiveStore` 及 MySQL repository 新增按 `(tenant_id, store_id)` 查询的可信门店解析；同时校验目标租户、门店 ID、存在性与启用状态。单测证明查询 tenant 参数来自可信目标租户，其他租户/不存在门店和停用门店均拒绝。
- 新增独立平台 Catalog API/controller：路径统一为 `/api/v1/platform/tenants/{tenantId}/stores/{storeId}/...`，由 platform authenticator、target tenant middleware、DB-backed store resolver 构造 platform Actor。覆盖现有 27 个非 publish 操作（目录实体、绑定、门店 SKU override、草稿菜单、最新发布菜单）；平台 publish 路由刻意不存在。
- 本轮未连接数据库、未设置 DSN、未执行 migration；保留已有 dirty work。

## Iteration 6 Progress
- 新增 `00009_catalog_platform_publisher.sql`：`store_menu_publications.published_by` 改为可空并新增 `platform_published_by`；CHECK 强制租户用户发布者与平台发布者恰好二选一，两列分别保留 tenant-user 复合 FK 与独立 platform-admin FK。Down 在存在平台发布记录时会安全失败，而非伪造或丢失 actor。
- `MenuPublication`、DAO/DO/entity、MySQL repository 已支持两类发布者。写入时空 actor 显式转 SQL NULL；平台发布记录只填 `platform_published_by`，绝不把平台 ID 填入 `published_by`。
- 平台发布与 `platform_audit_events` 插入纳入同一个 `WithinPublishTransaction`：audit action=`catalog.menu.publish`，主体为 platform admin，目标租户与 publication resource 明确；任一写入失败会整体回滚。tenant publish 保持旧授权和 tenant publisher FK，且不生成平台审计。
- 新增平台 publish API `/api/v1/platform/tenants/{tenantId}/stores/{storeId}/menu/publish`，沿用 platform auth、可信 tenant/store resolver 和幂等键。响应通过互斥的 `publishedBy` / `platformPublishedBy` 表达 publisher type/ID。
- 单测覆盖 migration 互斥/FK 不变量、平台 publisher + 同事务审计、租户 publisher 不产生平台身份/审计；未设置 DSN、未连接数据库、未执行 migration。

## Iteration 7 Progress
- Dining `Actor` 新增 `PlatformAdminID`，授权要求 tenant user 与 platform admin 严格二选一；平台 actor 仍强制可信 TenantID/StoreID 匹配，但不调用租户 AuthorizationProvider。单测覆盖合法平台全生命周期、混合/缺失/非法 actor 和 store mismatch。
- 新增 `00010_dining_platform_actor.sql`：`dining_sessions` 的开台/关台分别支持互斥 tenant actor 与 platform actor；保留 tenant-user 复合 FK，新增 platform-admin FK，并重写 open/close CHECK，确保打开会话无 close actor、关闭会话恰有一种 close actor。
- Dining repository 在平台开台/关台时分别写 `platform_opened_by` / `platform_closed_by`，空 tenant actor 显式写 SQL NULL。区域创建、餐桌创建、开台、关台的平台审计均与业务写入处于同一事务，action/resource/target tenant/store 明确；租户写入不生成平台审计。
- 新增独立平台 Dining 6 个 API，路径统一为 `/api/v1/platform/tenants/{tenantId}/stores/{storeId}/dining/...`，controller 仅由 platform claims、可信 tenant context 和 DB-backed store resolver 构造 Actor，并注册在 platform middleware 路由组。
- 本轮未设置 DSN、未连接数据库、未执行 migration；保留已有 dirty work。

## Iteration 8 Progress
- 新增 `00011_order_platform_actor.sql`：`orders.created_by`、`order_items.created_by`、`order_events.actor_user_id`、`order_item_returns.returned_by` 均新增独立 platform actor 字段；tenant/platform actor 由 CHECK 严格二选一，并分别保留 tenant-user 复合 FK 与 platform-admin FK。平台审计 request ID 同步扩至 128 字符以匹配订单幂等键上限；Down 遇平台记录会安全失败。
- Order `Actor` 新增 `PlatformAdminID`，授权要求 tenant user 与 platform admin 严格二选一；平台 actor 仍强制可信 tenant/store 匹配，但不查询租户 RBAC。创建、挂起/恢复、状态流转、加菜、退菜五条 service 路径均将平台身份传播到专用字段；订单/订单项 creator 与幂等哈希也区分 actor 类型。
- 五类 repository mutation 均在原业务事务内写入专用 platform actor 字段和 `platform_audit_events`；租户 actor 空值显式写 SQL NULL，平台审计失败会回滚业务写入。同步更新 Order 四张表的 DAO/DO/entity 元数据，测试覆盖平台全 mutation bypass/传播及缺失、混合、非法、门店不匹配 actor 拒绝。
- 本轮未新增平台 Order HTTP 路由，留待下一轮；未设置 DSN、未连接数据库、未执行 migration，保留已有 dirty work。

## Iteration 8 Reflection
1. 平台身份与员工管理，以及 Catalog、Dining、Order 三个业务域的 actor schema/service/repository 原子审计已形成一致模式。
2. 逐域扩展明确 `PlatformAdminID`、互斥数据库约束、同事务平台审计的策略有效，可结构性避免冒充租户用户。
3. Order 的幂等事务比前两域复杂，必须把 actor 纳入哈希并确保 replay 不重复审计；本轮已处理。当前 Order 尚缺平台 HTTP 暴露，Finance 与平台前端仍未开始。
4. 下一轮应先补齐 5 个平台 Order API/controller 与可信 store resolver 接线及 HTTP 测试；随后开始 Finance actor/FK 全面盘点，不应在未迁移 actor 前开放平台 mutation。
5. DAO/DO/entity 因禁止连接数据库无法运行基于数据库的 codegen，本轮按 migration 同步维护；最终接入远程数据库后应由操作者按项目 codegen 流程复核生成结果。

## Iteration 9 Reflection
1. 已完成独立平台账号/会话/token、可信 target tenant、租户目录和员工管理；Catalog、Dining 已形成平台 HTTP 闭环，Order 已完成 actor migration、service/repository 与事务审计。
2. 当前最有效的实现模式是独立 platform API/controller + 平台 claims/context，领域 Actor 明确 tenant/platform 二选一，数据库用互斥 CHECK/FK 并把平台审计放进业务事务。
3. 当前主要缺口不是身份基础设施，而是 Order 的平台 HTTP 暴露、Finance 的多 actor 字段改造，以及平台前端。数据库禁止连接并不阻塞静态实现和单元测试，但使 migration/codegen/integration 只能由后续获授权的远程环境复核。
4. 继续逐域完成端到端切片，不提前开放 actor schema 尚未迁移的 mutation；平台 HTTP 必须复用 DB-backed tenant/store resolver，不能仅凭路径参数构造 actor。
5. 本轮优先补齐 5 个平台 Order API/controller 和 HTTP 边界测试；之后盘点 Finance 全部 actor/FK，下一轮按风险拆 migration、service、repository 与平台路由。

## Iteration 9 Progress
- 新增独立平台 Order API/controller，完整覆盖创建订单、挂起/恢复、状态流转、加菜、退菜 5 个操作；路径统一为 `/api/v1/platform/tenants/{tenantId}/stores/{storeId}/orders...`，并注册到仅使用平台认证和目标租户 middleware 的路由组。
- 平台 Order controller 只从 `PlatformClaimsFromContext`、`TargetTenantFromContext` 与 `ResolveActiveStore` 构造 actor，绝不读取普通租户 claims 或信任 body/header tenant。HTTP 测试逐一调用 5 条路由，证明未认证拒绝、可信 tenant/store 被解析、`UserID` 为空且 `PlatformAdminID` 原样进入领域服务。
- 完成 Finance 平台化盘点：现有 9 条租户 API（7 mutation、2 query），共有 10 个 tenant-user actor FK，分布于 audit_events、shifts、payment_intents、payment_transactions、refunds、refund_transactions、cash_movements。现有所有 mutation 都在事务内写域审计，但平台化还需处理班次所有权双身份语义、退款决策 CHECK、域审计与 platform_audit_events 同事务双写。
- 本轮未连接数据库、未设置 DSN、未执行 migration；保留已有 dirty work。

## Verification
- 每轮记录精确命令与结果。
- 最终至少：`cd apps/api-server && go test ./... && go vet ./...`; `cd apps/cashier-desktop && go test ./... && go vet ./...`; `cd apps/cashier-desktop/frontend && pnpm build`; repo root `git diff --check`。
- 未显式提供远程 DB 测试授权，不运行 integration tests with DSN，也不运行迁移。

## Iteration 1 Progress
- 新增 `00008_platform_admin_identity.sql`：独立 `platform_admins`、`platform_auth_sessions`、`platform_audit_events`，平台账号无 tenant FK；审计事件可选关联目标租户但明确关联平台身份。
- 普通租户访问令牌新增强制 `identityType=tenant_user`；新增 `PlatformAccessClaims` 及 platform token 签发/解析，单测证明两类 token 不能被对方解析。下一轮平台认证应使用单独 audience 的 TokenManager，从而形成 audience + type 双重隔离。
- 完整替换 `scripts/create-super-admin.sql`：现在仅创建 `platform_admins`，不触碰 tenants/users/roles/stores；恢复安全占位值并加入格式、占位、重复检查。
- 审查确认约 20 个 business actor 外键引用 tenant users。平台读取可安全用验证后的 target tenant 包装；平台 mutation 必须逐域改 schema/仓储审计，禁止冒充租户用户。

## Iteration 2 Progress
- 新增 `PlatformAuthenticationService`：独立登录、refresh rotation/replay rejection、访问令牌实时会话与管理员状态校验、logout、current admin；未知账号仍执行 dummy bcrypt。
- 新增 `MySQLRepository` 的平台身份和平台会话实现，仅访问 `platform_admins` / `platform_auth_sessions`，登录创建会话和 last_login 更新在单事务中。
- 新增平台专用 middleware/context key 及 `/api/v1/platform/auth/login|refresh|logout`、`/api/v1/platform/me`。普通租户路由继续使用租户 middleware；平台路由只能使用平台 middleware。
- 配置新增 `auth.platformAudience=nova-pos-platform-admins`；启动时强制与租户 audience 不同。平台和租户 TokenManager 分开构建，再叠加 identityType 检查形成双重隔离。
- fake repository 单测覆盖平台登录、刷新轮换、刷新重放拒绝、实时认证、注销失效、错误密码、停用账号和租户 token 被平台认证拒绝。

## Iteration 3 Progress
- 新增平台租户目录 model/service/repository：分页/关键词/状态查询全部租户、按 ID 获取租户；平台可查看停用租户详情。
- 新增目标租户 middleware：只从路由 `{tenantId}` 读取，调用 DB-backed resolver 后将可信 `ManagedTenant` 放入独立 context；控制器不再信任 body/query/header tenant 值。员工与业务服务另外要求目标租户启用。
- 新增平台员工只读 API：跨租户员工列表/详情、角色选项、门店选项。service 在访问仓储前重新验证目标租户存在且启用，测试证明停用租户不会触发员工查询。
- 修正此前错误的租户级 super_admin 隐藏：移除用户列表/详情/写锁的角色过滤。真正平台管理员位于独立 `platform_admins`，天然不会出现在 tenant `users`；租户内员工无须因角色名被隐藏。角色分配保护暂时保留，后续结合 tenant role 产品定义复核。
- 本轮员工写操作刻意未复用 tenant `ManagementActor`，因为该路径会把 platform ID 写入 `audit_events.actor_user_id` 并违反 tenant-user FK。下一轮实现以 `platform_audit_events` 为准的事务写仓储。

## Iteration 4 Progress
- 平台员工管理 API 已补齐创建、资料更新、启停、密码重置、角色替换和门店替换；控制器只使用平台 claims 的 admin ID 与 middleware 注入的可信目标租户。
- 新增独立平台员工写仓储：员工数据变更、token_version 递增、租户员工会话撤销和 `platform_audit_events` 插入位于同一个数据库事务。审计主体只使用 `platform_admin_id`，不会写入租户 `audit_events.actor_user_id`。
- 平台员工服务统一验证：平台 admin ID 格式、启用目标租户、输入长度/ID/request ID、系统 bcrypt 规则。fake repository 测试证明 admin/tenant ID 原样传入可信写仓储、密码被哈希、停用租户在仓储调用前拒绝。
- `platform_audit_events.details` 记录 before/after；resource_type=`user`、resource_id 为租户员工 ID，target_tenant_id 明确标识受影响租户。

## Iteration 4 Reflection
1. 已完成独立平台身份、严格 token 隔离、可信目标租户、租户目录及员工完整读写闭环。
2. 有效做法是平台 API/claims/context/audit 全部分离，复用既有数据校验 helper 但不复用 tenant actor，从结构上防止身份混淆。
3. 最大剩余成本是订单/财务等业务表约 20 个强制 tenant-user actor 外键；平台 mutation 不能直接调用原服务写路径。
4. 调整后策略：先覆盖 catalog 中不依赖 actor FK 的读写并抽取平台 domain actor；随后为 dining/order/finance 增量 migration，显式保存 platform actor，逐域测试，不一次性删除所有 FK。
5. 下一优先级：catalog 平台路由与授权 bypass、catalog publish actor schema；再处理 dining/order、finance。

## Iteration 5 Reflection
1. 平台身份、会话、token 隔离、可信目标租户、租户目录和员工完整管理已经形成可测试闭环；当前主要剩余工作集中在四个业务域和平台前端。
2. 分离 platform claims/context/audit、只复用 tenant-scoped repository 参数的策略工作良好，能够避免平台身份冒充 tenant user。
3. Catalog 现有 service 有约 24 个方法，统一通过 `authorize(actor, storeID, permission)`；绝大多数 repository 写入不记录 actor，但菜单发布把 `actor.UserID` 写入强制 tenant-user FK 的 `store_menu_publications.published_by`。直接把 platform ID 填进去不可行。
4. 方案应调整为：扩展 domain Actor 明确 `PlatformAdminID`，authorize 仅在该字段合法且 UserID 为空时进入 platform 分支，同时仍要求可信 TenantID/StoreID；平台 controller 复用输入/响应转换，但使用独立平台 API 路径。菜单发布需新 migration/模型支持 tenant publisher 与 platform publisher 二选一，并写 platform audit。
5. 下一优先级：先实现 catalog Actor/platform authorization 单测和平台 catalog controller 的代表性/完整路由，再处理 publish schema；避免复制接口时遗漏或意外开放 tenant 路由。

## Verification
- 2026-10-29（未设置任何数据库 DSN，未连接/运行 migration）：`cd apps/api-server && gofmt -w internal/service/identity/security.go internal/service/identity/security_test.go internal/migration/migration_test.go && go test ./internal/service/identity ./internal/migration` → PASS (`identity` 5.977s, `migration` 0.658s)。
- `git diff --check -- apps/api-server/internal/service/identity/security.go apps/api-server/internal/service/identity/security_test.go apps/api-server/internal/migration/migration_test.go apps/api-server/internal/migration/sql/00008_platform_admin_identity.sql scripts/create-super-admin.sql` → PASS（无输出）。
- 一次失败的验证只因在 repo root 使用了 API 内相对路径，gofmt 报文件不存在；未触发测试或 DB 操作，随后以上正确命令通过。
- 2026-10-29（仍未设置 DSN）：`cd apps/api-server && gofmt -w internal/model/identity.go internal/service/identity/platform_authentication.go internal/service/identity/platform_authentication_test.go internal/service/identity/platform_repository_mysql.go internal/service/middleware/auth.go internal/bootstrap/auth.go && go test ./internal/service/identity ./internal/service/middleware ./internal/bootstrap` → PASS。
- `cd apps/api-server && gofmt -w api/platform/platform.go api/platform/v1/auth.go internal/controller/platform/platform.go internal/controller/platform/platform_v1.go internal/cmd/cmd.go && go test ./api/platform/... ./internal/controller/platform ./internal/service/identity ./internal/service/middleware ./internal/bootstrap ./internal/cmd` → PASS。
- 2026-10-29（未设置 DSN；integration tests 按既有条件跳过）：`cd apps/api-server && go test ./...` → PASS（所有包；identity 9.328s）。
- 2026-10-29（未设置 DSN）：`cd apps/api-server && gofmt -w internal/service/identity/platform_management.go internal/service/identity/platform_user_management_repository_mysql.go internal/service/identity/platform_management_test.go api/platform/v1/management.go api/platform/platform.go internal/controller/platform/platform_management_v1.go && go test ./internal/service/identity ./internal/controller/platform ./api/platform/... ./internal/cmd` → PASS。
- `cd apps/api-server && go test ./... && go vet ./... && cd ../.. && git diff --check` → PASS（所有 Go 包测试/vet 和全仓 diff whitespace 检查；未连接数据库）。
- 2026-10-29 Iteration 5（未设置 DSN、未连接数据库）：`cd apps/api-server && gofmt -w internal/service/catalog/catalog.go internal/service/catalog/catalog_test.go && go test ./... && go vet ./... && cd ../.. && git diff --check` → PASS。平台 Catalog API/controller、可信门店 resolver、严格 actor 分支均参与全包编译和测试。
- 2026-10-29 Iteration 6（fresh shell 可重跑；不设置数据库相关环境变量）：在仓库根目录运行 `cd apps/api-server && go test ./... && go vet ./... && cd ../.. && git diff --check` → PASS（全 Go test/vet 与 whitespace check；integration tests 未提供 DSN 因而不访问 DB）。
- 2026-10-29 Iteration 7（fresh shell 可重跑；不设置数据库相关环境变量）：在仓库根目录运行 `cd apps/api-server && go test ./... && go vet ./... && cd ../.. && git diff --check` → PASS（平台 Dining API、service、repository、migration 静态测试均参与；无 DSN，未访问 DB）。
- 2026-10-29 Iteration 8（fresh shell 可重跑；不设置数据库相关环境变量）：在仓库根目录运行 `cd apps/api-server && go test ./... && go vet ./... && cd ../.. && git diff --check` → PASS（Order migration/service/repository/DAO 静态元数据与全 Go 包参与；无 DSN，未访问 DB）。
- 2026-10-29 Iteration 9（fresh shell 可重跑；不设置数据库相关环境变量）：在仓库根目录运行 `cd apps/api-server && go test ./... && go vet ./... && cd ../.. && git diff --check` → PASS（平台 Order 5 路由、HTTP actor 边界与全 Go 包参与；无 DSN，未访问 DB）。
- 最终监控可重跑命令（完成前需再次执行）：`cd apps/api-server && go test ./... && go vet ./... && cd ../cashier-desktop && go test ./... && go vet ./... && cd frontend && pnpm build && cd ../../../.. && git diff --check`。

## Initial Notes
- 上一轮实现的登录 no-tenant、候选 bcrypt 唯一匹配、用户名索引 migration 是通用基础，可保留并融入平台/租户认证流程，但要重新评估租户内重复用户名的登录冲突产品行为。
- 上一轮 SQL `scripts/create-super-admin.sql` 在排序规则/断言方面修过，但整个模型错误，必须替换，避免误导用户。
- 确认 `frontend/wailsjs/go/models.ts` 已存在用户/生成改动，按最小差异修改，不重生成覆盖。
- 开始先更新 `.ralph/nova-platform-admin.md` 进度并分阶段推进；每轮真实进展后调用 `ralph_done` 继续，完成门槛前复核所有测试与数据库未操作约束。