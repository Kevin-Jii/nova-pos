# Nova POS 第一阶段：单门店餐饮现金闭环

## Goals

- 完成云端身份权限、菜单、桌台、订单、现金支付/退款、班次和审计领域。
- 完成 Wails SQLite、本地订单、打印任务和同步队列。
- 完成收银客户端真实登录、选店、点餐和现金结账流程。
- 支持断网现金营业及恢复联网后的幂等同步。

## Checklist

- [x] 工程基线：本地默认配置、数据库迁移、统一响应/错误码、根开发脚本
- [x] 身份权限：租户、门店、用户、角色、权限、功能菜单及数据范围
- [x] 登录、刷新令牌、选店、当前用户权限与菜单 API
- [x] 菜单维护：分类、菜品、SKU、规格、加料、套餐、菜单发布
- [x] 桌台与点餐：区域、桌台、堂食/外带、挂单、加菜、退菜、订单状态机
- [x] 现金支付/退款、班次、钱箱和操作审计
- [ ] Wails SQLite schema、repository、Cloud API Client 和同步 outbox/inbox
- [ ] 扫码枪输入、打印任务、失败重试和补打
- [ ] Vue 路由、Pinia、权限菜单及真实收银交互
- [ ] 云端与桌面端自动化测试、构建和离线/重连验收
- [ ] 文档和 OpenAPI 与实际实现一致

## Verification

- Iteration 1：新增 MySQL 迁移运行器、`00001_identity.sql` 身份权限表结构及静态测试。
- `cd apps/api-server && make verify` 通过：Go test、vet、build。
- Apollo 改为生产显式启用，本地默认 file；移除 `hack/config.yaml` 中硬编码的远程数据库凭据。
- Iteration 1 后半：新增稳定业务错误码、统一 JSON 响应、请求 ID、正确的 HTTP 状态映射；真实 `/api/v1/health` 替换 Hello 模板。
- 冒烟验证：健康接口返回 HTTP 200、业务码 0 和 `X-Request-ID`；未知路由返回 HTTP 404、业务码 10004。
- 根 `Makefile` 新增 API、前端、Wails 和全量验证入口；`make verify` 通过云端 test/vet/build、前端 typecheck/build、桌面 test/vet/build。
- OpenAPI 删除未实现的 products 声明，只保留真实健康接口及响应信封。
- Iteration 1 时尚未连接实际 MySQL；该阻塞已在 Iteration 3 通过本地 MySQL 8.4 真实迁移解除。
- Iteration 2：新增 `auth_sessions` 迁移，支持刷新令牌摘要、过期、撤销、设备和 Token 版本。
- 实现密码 bcrypt 哈希/校验、HS256 访问令牌签发和严格 issuer/audience/expiry 校验、256-bit 随机刷新令牌及 SHA-256 存储摘要。
- 实现登录、刷新令牌原子轮换、旧令牌重放拒绝、注销会话的领域服务和 Repository 端口。
- 实现多角色权限去重合并、数据范围优先级、门店范围排序，以及按菜单授权和权限编码生成动态菜单树。
- 身份安全和授权测试覆盖正确/错误密码、停用用户、JWT 过期、刷新轮换/重放拒绝、菜单祖先补全和多角色合并；`cd apps/api-server && make verify` 通过。
- Iteration 3：通过 Homebrew 安装并启动 MySQL 8.4.13；创建仅限本机的 `nova_pos_dev` 账号，随机密码存放在权限受限的 `~/.config/nova-pos/mysql.env`，未写入仓库。
- 在真实 MySQL 执行迁移 00001/00002，Goose status 显示版本 2；使用 GoFrame CLI v2.9.2 从迁移结果生成 12 张表的 DAO/DO/entity，未手写生成文件。
- 实现 `MySQLRepository`：租户编码+用户名查询、用户查询、会话创建/读取、带旧摘要条件的原子刷新轮换和撤销。
- `NOVA_POS_TEST_DATABASE_DSN=... make test-integration` 通过真实 MySQL Repository 生命周期测试，包括数据清理、会话轮换、旧摘要重放拒绝和撤销持久化；`make verify` 再次通过。
- Iteration 4：实现 `POST /api/v1/auth/login`、`/refresh`、`/logout`，更新 OpenAPI；HTTP 测试覆盖参数校验、错误密码、刷新轮换、缺失 Bearer、登出撤销和撤销后访问拒绝。
- 实现 Bearer 鉴权中间件：严格解析 Bearer，校验 JWT 后从 MySQL 重新检查用户 active、用户/会话 token_version、会话租户/用户归属、过期与撤销状态，只把已验证 claims 写入请求上下文。
- 修复刷新接口可由客户端注入任意 `storeId` 的漏洞：Refresh 不再接收 store，刷新后的 access token 不携带门店范围；门店只能由后续受校验的选店流程签发。
- API 运行时支持通过标准 `NOVA_POS_DATABASE_DSN` 安全覆盖 GoFrame 数据库配置，并拒绝误带 `mysql:` 前缀；生产环境强制 `NOVA_POS_AUTH_SECRET` 至少 32 字节，仓库密钥仅允许 development。
- 修复真实 MySQL 查询无记录时将 `sql.ErrNoRows` 错报 500 的问题；实际启动 API 验证 health 返回 200、未知身份登录返回 HTTP 401/业务码 10002。
- 本轮再次通过真实 MySQL `make test-integration`、API `make verify` 和 `git diff --check`。
- Iteration 5：实现 MySQL RBAC/数据范围 Repository 与 AuthorizationService；只加载 active 角色，合并多角色权限/菜单，`tenant` 范围读取租户全部 active 门店，其他范围只读取用户获授的 active 门店，并在所有关联查询中强制租户一致性。
- 实现受 Bearer 保护的 `GET /api/v1/me`、`/me/stores`、`/me/permissions`、`/me/menus` 和 `POST /api/v1/auth/select-store`；选店从数据库重新校验门店授权，仅重新签发同会话 access token，不轮换 refresh token。
- 已带门店范围的 access token 在每次鉴权时也会重新校验当前门店授权；授权被移除后立即返回 HTTP 403，避免等待 JWT 过期。
- 真实 MySQL 授权集成测试覆盖多角色权限去重、菜单祖先补全、assigned store 限制、tenant 全店范围、停用角色/门店排除及跨租户脏关联不可见；HTTP 测试覆盖当前用户四个查询、合法选店和非法选店 403。
- OpenAPI 升级到 0.4.0 并只声明真实接口；YAML 解析通过。真实 MySQL `make test-integration`、API `make verify`、根 `make verify` 和 `git diff --check` 全部通过。
- Iteration 14：OpenAPI 升级到 0.9.0，仅新增真实订单创建接口；明确 required `Idempotency-Key`、堂食/外带条件 sessionId、客户端选择结构、服务端成交规格/加料/套餐快照、行级金额语义及幂等回放响应。公共错误响应和订单成功响应均声明实际返回的 `X-Request-ID`。
- `make test-integration` 已纳入订单真实 MySQL suite，避免订单 integration 被全量命令遗漏。最终可复跑命令通过：Goose version=4；身份、授权、catalog、dining、order 全部真实 MySQL integration；API test/vet/build；根 verify（含 Vue typecheck/build、Wails test/vet/build）；OpenAPI YAML/ref/operationId；`git diff --check`。
- Iteration 13：订单创建 HTTP 纵向切片已接通。新增 `api/order/v1` 请求/响应、controller，并在生产 cmd 中构造 MySQL Repository/Service 和绑定受 Bearer 保护的 `POST /api/v1/stores/{storeId}/orders`；`Idempotency-Key` 作为 required header 进入 GoFrame 请求模型，Service 继续二次执行长度与空白校验。
- 订单 HTTP 测试覆盖未认证、未选店、跨店、缺少幂等头、空明细、fresh 权限撤销，以及成功请求到完整定价 command/response 的映射；API 全量 test/vet/build 和 `git diff --check` 通过。OpenAPI 0.9.0 与本轮完整真实 MySQL/根验证留待下一次推进。
- Iteration 12：完成订单创建领域模型、纯 Service 与 MySQL Repository。支持 dine_in/takeaway/quick_sale、不可变 publication snapshot v2 服务端定价、tenant/store scoped publication、通用幂等 processing lease/completed/failed 回放、过期 lease 接管，以及幂等行 → 堂食 session → publication 的固定锁序；订单、明细、`order.created` 事件和幂等结果在同一事务原子提交。
- 订单 Repository 真实 MySQL 集成测试覆盖 publication 跨租户/跨店隔离、外带原子写与回放、异 hash 冲突、有效/过期 processing lease、open/closed 堂食 session、同 key 并发仅创建一单；订单 package 全量 test、API 全量 test/vet/build 与 `git diff --check` 已通过。
- Iteration 11：完成区域/桌台与开关台纵向切片。新增独立 dining 领域模型、Service/Repository、HTTP controller/API DTO，并接入主路由；支持区域/桌台创建与列表、区域筛选、桌台占用及 open session 投影、开台和关台。
- 所有操作同时校验 selected-store claim、fresh store scope 和 `dining.read/manage/session.open/session.close` 权限，Repository 全程 tenant/store scoped。开台事务锁定桌台并校验桌台及区域 active，显式 SQL 排除 generated `active_table_id`，数据库唯一键兜底并发开台；关台锁 session 与活动订单，存在 draft/confirmed/preparing/ready 订单时拒绝释放桌台。
- Service 独立执行字符长度和 `SMALLINT UNSIGNED` 范围校验，Unicode note 按字符而非字节计数，空列表稳定返回 `[]`。单元/HTTP 测试覆盖 fresh 授权、未选店、跨店、输入边界与完整开关台路由；真实 MySQL 测试覆盖租户隔离、复合 FK、两路并发开台仅一成功、占用投影、活动订单阻止关台、完成订单后关台、重复关台冲突及关台后重开。
- OpenAPI 升级到 0.8.0，仅声明真实 dining 接口并通过 YAML、内部 `$ref` 与 operationId 唯一性验证；Goose status=4、真实 MySQL integration、API/root verify、race 定向测试和 `git diff --check` 均通过。桌台与点餐 checklist 仍不勾选，订单创建/挂单/加菜/退菜/状态机留待后续轮次。
- Iteration 10：新增 `00004_dining_ordering.sql`，建立区域、桌台、就餐会话、订单、订单明细、退菜事实、订单事件与通用幂等请求 8 张表；同桌单一 open session 使用 nullable generated column + unique key，堂食/外带约束、订单/明细金额等式、状态集合、复合 tenant/store 外键及幂等唯一键均由 MySQL 约束。
- 订单引用不可变菜单发布版本，`store_menu_publications` 新增 `(tenant_id, store_id, id)` 唯一键；订单明细保存规格/加料/套餐与成交金额快照，订单事件以 Repository 合约及生产权限保持 append-only，状态机和累计退菜上限留给后续锁行事务 Service。
- 使用临时隔离数据库真实执行 00001–00004 Up、00004 Down、00004 Up，确认版本 4 与 8 张新表后才升级开发库；开发库 Goose status=4。使用 GoFrame CLI v2.9.2 从真实 MySQL 8.4 生成新增 8 表 DAO/DO/entity，未手写生成层。
- 迁移静态测试覆盖文件顺序、8 表、生成列唯一约束、关键复合 FK、金额/类型约束、权限、append-only 与逆依赖 Down；真实 MySQL integration、API/root verify 和 `git diff --check` 均通过。桌台与点餐 checklist 暂不勾选，Repository/Service/API 留待下一轮。
- Iteration 9：DraftMenu 与不可变发布 snapshot 升级到 schema v2，完整嵌套 active 规格组/值、SKU 已选规格值、加料组/项、套餐/分组/选项及门店最终可售状态；所有集合稳定输出非 nil 数组，并按 `sort_order,id` 排序。
- 草稿投影使用一致性事务，按基础树、规格、SKU 规格、加料、套餐分批查询和内存组装，避免多路一对多 JOIN 的笛卡尔积；所有查询继续 tenant/store scoped，disabled 关联不会进入菜单。
- 发布在幂等命中检查后执行套餐完整性校验：combo 商品必须有 active 定义和分组，每组 active options 不少于 minSelect，默认项数量必须位于 min/max；门店临时 unavailable 不阻止结构发布。无效草稿返回 conflict，已发布幂等键仍返回原不可变版本。
- 修复审查发现的套餐投影标识问题：option `id` 为 option row ID，并独立输出目标 `skuId`；OpenAPI 升级到 0.7.0，使用明确 `MenuSnapshotV2`，不再以任意 object 表达 snapshot。
- Service、HTTP、真实 MySQL 测试覆盖完整 v2 嵌套、active filtering、nullable override、稳定标识、全部套餐发布冲突及幂等优先语义。Goose status=3、真实 MySQL `make test-integration`、API/根 `make verify`、Ruby OpenAPI 解析及 `git diff --check` 全部通过；菜单维护 checklist 至此闭环。
- Iteration 8：补齐套餐、套餐分组、套餐选项的领域模型、MySQL Repository、Service 和 HTTP API；套餐创建事务锁定租户商品并强制 `product_type=combo`，套餐选项事务校验同租户 group/combo/SKU，价格差使用可为负的 int64。
- 补齐门店 SKU override GET/PUT：价格与可售字段使用 nullable 完整替换语义，显式 `0`/`false` 不与继承混淆，两字段均为 null 时删除无意义覆盖行；Service 强制 URL 门店与 selected-store claim 一致并执行 fresh `catalog.read`/`catalog.write` 授权，Repository 再校验 tenant/store/SKU。
- Service/HTTP 测试覆盖套餐三层创建读取、负价格差、非法范围、override null/0/false、负价和门店不匹配；真实 MySQL 测试覆盖 standard 商品拒绝套餐、重复关联、跨租户 SKU、override upsert/delete 与 DraftMenu 即时投影。OpenAPI 升级到 0.6.0；Goose status=3、真实 MySQL `make test-integration`、API/根 `make verify`、Ruby YAML 解析及 `git diff --check` 全部通过。
- Iteration 7：补齐规格组/规格值、商品规格组绑定、SKU 规格值绑定的领域模型、MySQL Repository、Service 和 HTTP API；SKU 绑定在事务内校验所属商品已绑定对应规格组，并阻止 single 规格组在同一 SKU 上绑定多个值。
- 补齐加料组/加料项、商品加料组绑定的领域模型、MySQL Repository、Service 和 HTTP API；加料金额保持 int64 最小货币单位，商品覆盖选择范围支持 nullable 继承并按最终有效范围校验。
- 新增接口全部复用已选门店、fresh authorization 和 `catalog.read`/`catalog.write` 权限边界；OpenAPI 升级到 0.5.0，仅声明真实已实现接口。
- 单元测试覆盖 fresh authorization、规格/加料输入校验及完整创建读取绑定链路；HTTP 测试覆盖 11 个新增真实路由；真实 MySQL 集成测试覆盖租户隔离、缺失关联、single 规格冲突及 nullable 加料覆盖。Goose status=3、`make test-integration`、API/根 `make verify`、Ruby YAML 解析和 `git diff --check` 全部通过。
- Iteration 6：新增 `00003_catalog.sql`，完整建立分类、SPU、SKU、规格组/值、商品规格、加料组/项、商品加料、套餐/分组/选项、门店 SKU 价格与可售覆盖、菜单发布状态和不可变 JSON 快照共 16 张表；金额使用 BIGINT 最小货币单位，跨租户引用使用复合外键。
- 真实 MySQL 首次执行 00003 时发现 binary log 环境下普通迁移账号无 SUPER 权限创建 trigger；已清理 MySQL 非事务 DDL 残留并调整为 Repository 只暴露 Insert/Read 的 append-only 合约、生产账号禁止 publication UPDATE/DELETE，避免依赖高权限 trigger。重新迁移成功，Goose 当前版本为 3。
- 使用 GoFrame CLI 从真实 MySQL 生成全部 16 张 catalog 表的 DAO/DO/entity，未手写生成层。
- 实现 catalog MySQL Repository 与发布事务：tenant-scoped 分类/商品/SKU 创建读取，active 草稿菜单与门店覆盖价/可售状态投影，state row + `SELECT ... FOR UPDATE` 串行分配版本，幂等键去重，写入快照 SHA-256，并查询最新发布版本。
- 实现受 Bearer、已选门店和 fresh catalog 权限保护的分类/商品/SKU 创建读取，以及门店菜单草稿、幂等发布、最新发布查询 API；金额 DTO 使用 int64，发布要求 `Idempotency-Key`。规格、加料、套餐写 API 尚未实现，因此菜单 checklist 不提前勾选。
- 真实 MySQL catalog 集成测试覆盖租户隔离、父外键/重复键错误映射、停用数据过滤、门店覆盖、int64 金额、发布幂等与连续版本；HTTP 测试覆盖未选店拒绝、门店不匹配、CRUD、草稿和发布。Goose status=3、真实 MySQL `make test-integration`、API/根 `make verify`、OpenAPI YAML 解析和 `git diff --check` 全部通过。

## Final Verification

- Exact monitor-rerunnable command: `set -a; source "$HOME/.config/nova-pos/mysql.env"; set +a; cd apps/api-server && make migrate-status && NOVA_POS_TEST_DATABASE_DSN="$NOVA_POS_DATABASE_DSN" make test-integration && make verify && cd ../.. && make verify && ruby -e "require 'yaml'; d=YAML.safe_load(File.read('packages/api-contracts/openapi.yaml'), aliases: true); abort 'version' unless d.dig('info','version') == '1.7.0'; refs=[]; walk=lambda{|x| x.is_a?(Hash) ? x.each{|k,v| refs << v if k=='$ref'; walk.call(v)} : (x.each{|v| walk.call(v)} if x.is_a?(Array))}; walk.call(d); refs.each{|r| next unless r.start_with?('#/'); n=d; r.delete_prefix('#/').split('/').each{|p| n=n.fetch(p.gsub('~1','/').gsub('~0','~'))}}; ops=[]; d.fetch('paths').each_value{|p| p.each{|m,o| ops << o['operationId'] if %w[get post put patch delete].include?(m)}}; abort if ops.any?(&:nil?) || ops.uniq.length != ops.length; abort unless d.dig('paths','/api/v1/stores/{storeId}/orders','post','operationId') == 'createOrder'; abort unless d.dig('paths','/api/v1/stores/{storeId}/orders/{orderId}/held','patch','operationId') == 'setOrderHeld'; abort unless d.dig('paths','/api/v1/stores/{storeId}/orders/{orderId}/status','patch','operationId') == 'transitionOrder'; abort unless d.dig('paths','/api/v1/stores/{storeId}/orders/{orderId}/items','post','operationId') == 'addOrderItems'; abort unless d.dig('paths','/api/v1/stores/{storeId}/orders/{orderId}/items/{itemId}/returns','post','operationId') == 'returnOrderItem'; abort unless d.dig('paths','/api/v1/stores/{storeId}/orders/{orderId}/payments/cash','post','operationId') == 'createCashPayment'; abort unless d.dig('paths','/api/v1/stores/{storeId}/orders/{orderId}/refunds/cash','post','operationId') == 'requestCashRefund'; abort unless d.dig('paths','/api/v1/stores/{storeId}/refunds/{refundId}/decision','post','operationId') == 'decideCashRefund'; abort unless d.dig('paths','/api/v1/stores/{storeId}/refunds/{refundId}/complete','post','operationId') == 'completeCashRefund'; abort unless d.dig('paths','/api/v1/stores/{storeId}/audit-events','get','operationId') == 'listAuditEvents'; abort unless d.dig('paths','/api/v1/stores/{storeId}/cash-drawers','get','operationId') == 'listCashDrawers'; abort unless d.dig('paths','/api/v1/stores/{storeId}/cash-drawers','post','operationId') == 'createCashDrawer'; abort unless d.dig('paths','/api/v1/stores/{storeId}/shifts','post','operationId') == 'openCashShift'; abort unless d.dig('paths','/api/v1/stores/{storeId}/shifts/{shiftId}/close','post','operationId') == 'closeCashShift'; puts 'OpenAPI 1.7.0 parse/ref/operationId passed'" && git diff --check`

- Iteration 15：完成 draft 订单挂起/取回领域与 Repository 事务基础。`order.modify` fresh authorization、selected-store 校验后，只允许 draft 在 `held=false/true` 间变更；重复设为当前值冲突，tenant/store scoped 锁定订单，更新与 `order.held`/`order.resumed` append-only 事件原子提交并分配连续 sequence。该操作只锁订单行，不锁 session，避免与关台的 session → orders 锁序形成反转。
- 单元测试覆盖 `order.modify` 权限与门店边界；真实 MySQL 测试覆盖挂起、取回、重复挂起冲突、跨店不可见、事件 payload/type/连续序号及原创建幂等回放不受影响。`go test ./internal/service/order` 与真实 MySQL 定向 integration 通过。
- Iteration 16 反思检查点：身份、授权、菜单、桌台和订单创建已形成真实纵向能力，迁移/领域/Repository/HTTP/OpenAPI 分层及真实 MySQL 验证持续有效；Iteration 15 的挂单事务保持只锁订单，不反转关台 session → orders 锁序。当前无外部阻塞，但桌台点餐仍缺加菜、退菜与一般状态机，且每项同时铺开会显著增加事务风险。因此继续按窄纵向切片推进：本轮先闭环挂单 HTTP 与契约，下一轮优先实现显式状态转换，再做加菜和退菜。
- Iteration 16：接通 `PATCH /api/v1/stores/{storeId}/orders/{orderId}/held`。请求以 `*bool` 区分显式 `false` 与缺失字段，控制器从可信 claims 构造 actor，Service 权威执行 selected-store、fresh store scope 与 `order.modify` 校验；HTTP 测试覆盖挂起响应和权限实时撤销。
- OpenAPI 升级到 1.0.0，仅声明真实挂单/取单 PATCH，明确只允许 draft、重复值/非 draft 返回冲突，并新增 held request/result/envelope schema。API `make verify`、完整真实 MySQL `make test-integration`、OpenAPI YAML/ref/operationId 和 `git diff --check` 均通过。
- Iteration 17：完成显式订单状态机的 Service/Repository 事务基础。主路径严格为 `draft → confirmed → preparing → ready → completed`，取消仅允许 `draft|confirmed → canceled`；推进前三个制作状态要求 fresh `order.confirm`，完成要求 `order.complete`，取消要求 `order.cancel`。非法目标在 Repository 前拒绝，非法跳级、held 未取回、终态再次转换均冲突。
- 状态转换 tenant/store scoped 锁订单行，状态/`confirmed_at|completed_at|canceled_at` 与 append-only `order.status_changed` 事件原子提交；沿用已锁订单后分配连续 event sequence，不获取 session 锁，因此不反转关台的 session → orders 锁序。单元测试覆盖目标状态权限映射与错误权限；真实 MySQL 覆盖完整主路径、draft 取消、held 阻断、跳级拒绝、跨店隔离、时间戳和事件数量。完整 `make test-integration`、API `make verify` 与 `git diff --check` 通过。
- Iteration 18：接通 `PATCH /api/v1/stores/{storeId}/orders/{orderId}/status`，薄控制器只映射可信 actor、路径与目标状态，状态图及 fresh 权限继续由 Service 权威决定。HTTP 测试覆盖确认成功响应和权限实时撤销；测试同时发现 GoFrame 请求字段必须命名为 `Status` 才能稳定绑定 JSON `status`，已修正而未依赖 tag 的隐含行为。
- OpenAPI 升级到 1.1.0，仅新增真实状态转换 PATCH 与显式 request/result/envelope schemas，记录主路径、取消边、held 前置条件和分状态权限。API `make verify`、YAML/ref/operationId 及 `git diff --check` 通过；Repository 的完整真实 MySQL 状态路径沿用 Iteration 17 验证。
- Iteration 19：完成加菜 Service/Repository 事务基础。Service 执行 selected-store、fresh `order.modify`，只允许非 held 的 `draft|confirmed` 订单，并强制使用订单创建时保存的不可变 publication snapshot v2 重新定价规格/加料/套餐；规范化 items、tenant/store/order 纳入请求 SHA-256。
- Repository 使用单事务 `order.add_items` 幂等行 → order 行锁序；锁订单后分配递增 `batch_no` 和连续 `line_no`，插入成交快照明细、累加 subtotal/total、追加 `order.items_added` 事件并完成幂等响应。相同 key/hash 回放不重复写，异 hash 冲突；业务失败整体回滚，可修正后重试。单元测试覆盖 snapshot 定价与 `order.modify`；真实 MySQL 覆盖批次/行号、金额、事件、回放和异 hash 冲突。完整 `make test-integration`、API `make verify`、`git diff --check` 通过。
- Iteration 20 反思检查点：截至目前身份、菜单、桌台、订单创建、挂单和状态机均已纵向闭环，加菜也已有单事务幂等与真实 MySQL 证明；薄 HTTP 映射 + Service 权威规则 + tenant/store scoped Repository 的分层继续有效。当前无外部阻塞，剩余订单核心主要是退菜；风险集中在累计退菜数量、按历史成交价计算退菜金额及并发上限，不能只依赖 CHECK。调整为下一轮先做锁 order → item → cumulative returns 的退菜 Service/Repository，不同时扩展支付退款。
- Iteration 20：接通 `POST /api/v1/stores/{storeId}/orders/{orderId}/items`，required `Idempotency-Key`，请求复用完整规格/加料/套餐选择 DTO；控制器抽取共享 item 映射，避免创建与加菜协议漂移。HTTP 测试覆盖服务端 snapshot 定价后的响应与缺失幂等头拒绝。
- OpenAPI 升级到 1.2.0，仅新增真实加菜接口和显式 request/result/envelope，记录原 publication 定价、draft|confirmed/非 held 条件、fresh `order.modify`、幂等回放与冲突语义。完整真实 MySQL integration、API/root verify、OpenAPI YAML/ref/operationId 和 `git diff --check` 均通过。
- Iteration 21 反思检查点：身份、菜单、桌台、订单创建、挂单、状态机和加菜已形成 Service/MySQL/HTTP/OpenAPI 纵向闭环；Service 权威规则、tenant/store scoped Repository 与真实 MySQL 事务验证持续有效。当前无外部阻塞，主要风险转为退菜累计数量和金额分摊，不能使用浮点单价或只依赖 CHECK。调整为本轮先实现幂等请求 → order → item 锁序，并以累计目标金额减历史退菜金额计算本次退菜金额，确保部分退菜无舍入漂移、全退最终等于原明细成交总额；支付退款继续独立建模，不混入本轮。
- Iteration 21：完成退菜 Service/Repository 事务基础。Service 校验 selected-store、fresh `order.return`、非空原因、数量及幂等键，并对 tenant/store/order/item/quantity/reason 生成规范化 SHA-256。Repository 使用单事务 `order.return_item` 幂等行 → order → item 锁序，仅允许非 held 的 `confirmed|preparing|ready` 订单。
- 锁定明细后聚合历史 `order_item_returns`，累计数量不得超过原数量；使用大整数计算 `floor(lineTotal*cumulativeQty/originalQty) - priorReturnedAmount`，避免浮点/溢出/多次舍入漂移。退菜事实、明细 `partially_returned|returned`、订单 subtotal/total、`order.item_returned` 事件和幂等响应原子提交；这仍是菜品退回事实，不是支付退款。真实 MySQL 以 3 份/总额 1000 验证 333+667 全退归零、超量回滚、同 hash 回放、异 hash 冲突及状态/事件；单元测试覆盖权限与原因。完整 `make test-integration`、API `make verify`、`git diff --check` 通过。
- Iteration 22：接通受 Bearer 保护的 `POST /api/v1/stores/{storeId}/orders/{orderId}/items/{itemId}/returns`，required `Idempotency-Key`，薄控制器只映射可信 actor、路径、数量和原因；Service 继续权威执行 selected-store 与 fresh `order.return`。HTTP 测试覆盖完整退菜响应、缺失幂等头和权限实时撤销。
- OpenAPI 升级到 1.3.0，仅声明真实退菜接口及显式 request/result/envelope；明确允许状态、累计数量冲突、最小货币单位退菜金额、明细部分/全部退回状态，以及退菜不等同支付退款。迁移 status=4、完整真实 MySQL integration、API/root verify（含 Vue/Wails）、YAML/ref/operationId 与 `git diff --check` 均通过。至此区域/桌台、堂食/外带、挂单、加菜、退菜和状态机全部纵向闭环，勾选桌台与点餐 checklist；下一领域为现金支付/退款、班次、钱箱和审计。
- Iteration 23：新增 `00005_cash_finance.sql`，建立钱箱、班次、支付意图、支付尝试、成功支付交易、退款申请、退款交易和现金流水 8 表；现金渠道首期限定为 cash，金额使用 BIGINT 最小货币单位。单一开放钱箱班次由 generated `active_drawer_id` + unique key 兜底；支付意图/尝试/交易和退款申请/交易分离，退款复合外键强制归属原支付及订单，现金流水保存 signed 金额及支付/退款唯一引用。
- 新增 shift/payment/refund/cash/audit 细粒度权限；现有 audit_events 的 request_id 扩展为 128 字符，并将 store/actor 外键升级为 tenant-scoped。支付交易、退款交易、现金流水和审计继续以 Repository 合约/生产授权保持 append-only；累计支付/退款上限明确留给后续锁行事务，不能由 CHECK 实现。
- 使用本机管理员仅创建/授权临时隔离库：首次真实迁移发现同一 ALTER 复用旧外键名与隐式索引冲突，改为 scoped 约束名后完成 00001–00005 Up、00005 Down、00005 Up 和 8 表断言。开发库升级至 Goose 5；以 GoFrame CLI v2.9.2 从真实 MySQL 生成 8 表 DAO/DO/entity（移除误生成的 Goose 内部版本表文件，未手写生成层）。完整真实 MySQL 既有 integration、API/root verify（Vue/Wails）和 `git diff --check` 均通过；资金领域仍未勾选，下一轮实现钱箱/开关班 Service/Repository。
- Iteration 26 反思检查点：身份、菜单、点餐和钱箱班次已具备真实纵向链路；资金 schema 将意图、尝试、交易、流水和审计拆分正确，真实 MySQL 并发测试仍是发现资金竞态的关键手段。当前无外部阻塞，但支付与订单锁序存在潜在死锁：退菜采用 order 锁，而支付若先锁 shift 再 order，会与未来关班/退款组合难以统一。本轮将支付固定为 idempotency → order → shift → payment aggregate；关班只锁 shift 且不访问订单，因此不形成反向边。只实现现金支付 Service/Repository 与真实 MySQL，不同时接 HTTP 或退款。
- Iteration 25 反思检查点：身份、菜单、桌台点餐已闭环，资金域也已有真实迁移、生成层及钱箱/开关班事务；窄纵向切片、fresh authorization、tenant/store 双边界、显式锁序、append-only 事实和真实 MySQL 并发验证持续有效。当前无外部阻塞，主要不足是资金能力尚未暴露给客户端，且现金支付的锁序和累计应付上限风险高于普通 CRUD。调整为本轮只闭环钱箱/班次 HTTP 与 OpenAPI，不同时展开现金支付；下一轮再以幂等请求 → 班次 → 订单 → 支付聚合的固定锁序实现现金支付。
- Iteration 24：新增独立 finance model/Service/MySQL Repository，完成钱箱列表/创建与开班/关班事务基础。所有 Service 操作同时校验 selected-store 和 fresh `shift.read/open/close`、`cash.manage` 权限，并执行字段、非负金额和 requestId 边界校验。
- 创建钱箱在同事务追加 `cash_drawer.created` 审计；开班先 tenant/store scoped 锁 active 钱箱，显式 INSERT 排除 generated `active_drawer_id`，数据库唯一键兜底同钱箱并发开班，非零备用金同时写 sequence=1 的 append-only `opening_float` 现金流水和 `shift.opened` 审计；关班锁 shift 后聚合 signed 现金流水得到 expected，写 actual/variance 和 `shift.closed` 审计。真实 MySQL 覆盖跨店隔离、重复钱箱、两路并发开班仅一成功、1000 备用金/实点 950 得 -50、重复关班冲突、流水及审计原子写；finance suite 已纳入标准 `make test-integration`，定向 race、API verify 和 `git diff --check` 均通过。HTTP/OpenAPI 及现金支付/退款留待后续，资金 checklist 不提前勾选。
- Iteration 25：接通受 Bearer 保护的钱箱/班次 HTTP：`GET|POST /api/v1/stores/{storeId}/cash-drawers`、`POST /api/v1/stores/{storeId}/shifts`、`POST /api/v1/stores/{storeId}/shifts/{shiftId}/close`，并在生产 cmd 构造/bind finance Service。薄控制器从可信 claims 与中间件 `X-Request-ID` 映射输入，selected-store、fresh 权限、金额/状态规则仍由 Service 权威执行。HTTP 测试覆盖未认证、未选店、跨店、完整钱箱/开关班响应、request ID 进入审计命令及权限实时撤销。
- OpenAPI 升级到 1.4.0，仅声明上述真实接口及显式 drawer/shift request/result/envelope；记录并发开班冲突、opening float 流水、expected/actual/variance 口径与 append-only 审计。完整真实 MySQL integration、API/root verify（Vue/Wails）、YAML/ref/operationId 和 `git diff --check` 均通过。测试客户端还修正为 GET 不附带空白 JSON body，避免 GoFrame 无意义的绑定异常；现金支付/退款和审计查询仍待后续，资金 checklist 保持未完成。
- Iteration 26：完成现金支付领域与 MySQL 原子事务。Service 强制 selected-store、fresh `payment.cash.create`、正数应付和实收不少于应付，并对规范化 tenant/store/order/shift/amount/received 生成 SHA-256；Repository 固定 `idempotency → order → shift → payment aggregate` 锁序，只允许非 held 的 `confirmed|preparing|ready` 订单及当前 cashier 自己打开的 open shift，锁订单后累计 succeeded 支付不得超过订单总额。
- 同一事务写入 succeeded payment intent、attempt、transaction、按应付金额而非实收金额入账的 `cash_sale` 流水、`payment.cash.succeeded` 审计与 completed 幂等响应；同 hash 回放不重复写，异 hash 冲突，processing owner 不能被并发请求复用。真实 MySQL 覆盖 600 应付/1000 实收/400 找零、opening float 后流水 sequence=2、另一 cashier/closed shift 回滚、回放与 hash 冲突，以及订单剩余 400 时两路各付 400 恰一成功；最终 intent/attempt/transaction 各两条，关班 expected=2000。Goose 5、完整真实 MySQL integration、API/root verify（Vue/Wails）、OpenAPI 1.4.0 YAML/ref/operationId 与 `git diff --check` 均通过。现金支付 HTTP、现金退款和审计查询仍待后续，资金 checklist 保持未完成。
- Iteration 27：接通受 Bearer 保护的 `POST /api/v1/stores/{storeId}/orders/{orderId}/payments/cash`。required `Idempotency-Key` 独立于链路 `X-Request-ID`，薄 controller 从可信 claims、路径、header 和 body 映射现金支付输入，selected-store、fresh `payment.cash.create`、金额和事务规则继续由 Service/Repository 权威执行；生产 cmd 已整体 bind finance controller，无需额外路由接线。
- HTTP 测试覆盖未认证、未选店、跨店、缺少幂等头、实收小于应付、600/1000/400 成功响应、路径 orderId/header 幂等键映射及权限实时撤销。OpenAPI 升级到 1.5.0，仅新增真实现金支付 path 与明确 request/transaction/result/envelope schemas，记录可支付订单状态、本人 open shift、累计支付上限和幂等语义。最终精确命令在本轮修改后通过 Goose 5、完整真实 MySQL integration、API/root verify（Vue/Wails）、OpenAPI YAML/ref/operationId（含 `createCashPayment`）及 `git diff --check`。现金退款和审计查询仍待后续，资金 checklist 保持未完成。
- Iteration 28：完成现金退款三阶段 Service/MySQL 事务基础（本轮严格不新增 HTTP/OpenAPI，契约保持 1.5.0）。申请阶段要求 fresh `refund.cash.create`，以 `refund.cash.request` 幂等请求锁定 order → succeeded cash payment → refund aggregate 后写 pending 退款；审批/拒绝要求 fresh `refund.approve`，以 `refund.decide` 幂等并分别占用或释放可退额度；完成阶段再次要求 fresh `refund.cash.create`，以 `refund.cash.complete` 幂等按 order → cashier-owned open shift → payment → refund aggregate 锁序写 succeeded refund transaction、负数 `cash_refund` 流水、completed 状态和审计。
- 退款金额上限将 pending/approved/completed 全部计入占用，rejected 释放；聚合采用显式 int64 安全累加，异常/溢出拒绝。审批和完成在锁定 order/payment/refund 后重新校验关联归属，状态 UPDATE 强制 `RowsAffected=1`；三阶段 claim/complete 使用同一 owner，回放与异 hash 均不重复写事实。审计 action 统一为 `refund.cash.requested|approved|rejected|completed`。
- 真实 MySQL 纵向测试覆盖 request→approve→complete、幂等回放/hash 冲突、负退款流水、退款后关班 expected、reject 释放、两路并发退款额度恰一成功、错误 cashier/closed shift 全事务回滚，以及退款事实/交易/流水/审计数量与 action。finance/controller race、Go vet、完整真实 MySQL integration、API/root verify、OpenAPI 1.5.0 YAML/ref/operationId 和 `git diff --check` 均通过。
- Iteration 29：接通现金退款三阶段受 Bearer 保护的 HTTP 纵向切片：`POST /api/v1/stores/{storeId}/orders/{orderId}/refunds/cash` 申请、`POST /api/v1/stores/{storeId}/refunds/{refundId}/decision` 审批/拒绝、`POST /api/v1/stores/{storeId}/refunds/{refundId}/complete` 完成。三路均要求独立 `Idempotency-Key`，薄 controller 从可信 claims、路径/header/body 构造命令；selected-store、fresh `refund.cash.create|refund.approve`、状态与金额规则仍由 Service 权威执行，生产 cmd 原有 finance controller bind 自动暴露新路由。
- HTTP 测试覆盖缺失幂等头、申请字段映射、显式 `approve=true|false`（使用指针区分缺失与 false）、完成 shift 映射，以及申请/审批 fresh 权限撤销。OpenAPI 升级到 1.6.0，只声明已实现的三条退款接口、显式 request/refund/refund transaction/result/envelope schemas，并记录可退额度占用、本人 open shift、负现金流水及幂等冲突语义。
- Iteration 30：完成门店级操作审计查询纵向切片：受 Bearer 保护的 `GET /api/v1/stores/{storeId}/audit-events` 要求 selected-store 与 fresh `audit.read`，支持 action、resourceType、resourceId、requestId 精确筛选及 page/pageSize（最大 100）分页，按 `created_at DESC,id DESC` 稳定排序。Repository 始终 tenant/store scoped，返回 before/after JSON、actor、请求标识与总数，空集合稳定为 `[]`。
- Service/HTTP 测试覆盖筛选映射、分页边界、权限实时撤销；真实 MySQL 覆盖 completed refund 精确筛选、跨店不可见、第二页数量和总数。OpenAPI 升级到 1.7.0，新增 `listAuditEvents` 与显式 audit page schemas。至此钱箱、班次、现金支付、现金退款和操作审计均完成 Service/MySQL/HTTP/OpenAPI 与真实数据库闭环，现金资金 checklist 勾选。
- Working directory: `/Volumes/Application projects/project/nova-pos`
- Required preserved artifacts: `apps/api-server/internal/migration/sql/*.sql`、GoFrame 生成的 `internal/dao`/`internal/model/{do,entity}`、`packages/api-contracts/openapi.yaml`、真实 MySQL 本地开发库
- Result: Phase 1 整体仍未完成；截至 Iteration 30，云端现金资金域（钱箱、班次、现金支付、现金退款、操作审计）已闭环。Wails 本地离线/同步、扫码打印、Vue 真实收银交互、桌面自动化验收及最终文档仍明确未完成，不能输出 COMPLETE。

## Notes

- Iteration 1 已完成工程基线。
- Iteration 2 已完成身份认证和授权领域核心。
- Iteration 3 已完成真实 MySQL 迁移、生成 DAO 和身份会话 Repository。
- Iteration 4 已完成登录/刷新/注销 HTTP API 与鉴权中间件。
- Iteration 5 已完成 RBAC/数据范围查询、安全选店、当前用户/门店/权限/菜单 API，身份权限与认证 API 两项 checklist 已闭环。
- Iteration 5 反思：迁移作为结构来源、生成 DAO、领域端口、真实 MySQL 集成测试和 HTTP 测试的分层方式运行良好；真实数据库冒烟及时发现了 `sql.ErrNoRows` 映射问题。当前主要风险是工作区尚未形成首个 Git 提交、身份基础数据缺少正式初始化命令，以及后续领域量较大。下一阶段调整为继续每轮交付一个有真实迁移+Repository+API+测试的纵向领域，优先菜单维护，再进入桌台与订单；不再只做静态 UI 或纯协议声明。
- Iteration 6 反思检查点：身份闭环已可运行，继续复用“迁移 → GoFrame 生成层 → Repository/Service → HTTP → 真实 MySQL 集成测试”的交付路径。菜单领域包含分类、SPU/SKU、规格、加料、套餐和发布快照，本轮先完成完整数据模型及一个可用的草稿/发布纵向切片；未实现的写接口不提前计为菜单整项完成。工作区尚未建立首个 Git 基线仍是风险，后续应在稳定阶段按用户要求使用中文提交信息形成基线。
- Iteration 6 已完成菜单完整 schema 与分类/SPU/SKU/草稿/发布纵向切片；下一轮补齐规格、加料、套餐和门店覆盖写能力后再判断菜单 checklist 是否闭环。MySQL DDL 失败不会自动完整回滚是已验证风险，后续迁移必须在隔离数据库先跑，并避免要求应用账号具备 SUPER 等高权限。
- Iteration 7 已完成规格与加料写能力及三层测试；菜单 checklist 仍不勾选，因为套餐/分组/选项、门店 SKU override 写 API 尚未完成，且规格/加料尚需进入草稿与发布快照投影。下一轮优先实现套餐与门店覆盖，再统一扩展菜单投影并升级 snapshot schema version。
- Iteration 8 已完成套餐三层维护和门店 SKU override 写能力；菜单 checklist 仍不勾选，唯一主要缺口是将规格、加料、套餐完整投影到 DraftMenu 和不可变发布 snapshot，并补发布前组合完整性校验。下一轮集中完成投影、schemaVersion 升级及快照测试，再判断菜单领域闭环。
- Iteration 9 已完成 DraftMenu/snapshot v2、多批一致性投影及套餐发布前完整性校验，菜单维护 checklist 已闭环。下一轮进入桌台与点餐领域，继续采用迁移 → GoFrame 生成层 → Repository/Service → HTTP → 真实 MySQL 集成测试的纵向交付方式。
- Iteration 10 已完成桌台与点餐 schema、真实迁移和生成层，但未提前勾选领域 checklist。下一轮优先实现区域/桌台与开关台 Repository/Service/API，再实现订单创建、挂单、加菜、退菜与状态机。生成列 `dining_sessions.active_table_id` 在 GoFrame 模型中表现为普通字段，Repository 写入必须明确排除该字段。
- Iteration 10 反思检查点：隔离数据库先做 Up/Down/Up 有效规避了 MySQL 非事务 DDL 风险，复合唯一键配合复合 FK 能持续落实租户/门店边界，真实库生成层也保持了 schema 单一来源。当前不足是生成模型无法表达 generated column 只读语义、状态机与累计退菜约束不能仅靠 CHECK 完成；后续应使用明确写字段、事务锁行与集成测试，不引入 trigger。阶段剩余现金支付、桌面离线与真实 UI 链路较大，继续按可验收纵向切片推进，不扩大本轮范围。
- Iteration 11 反思检查点：截至目前身份、授权和菜单领域已闭环，桌台/订单 schema 与真实生成层已就绪；“迁移 → 生成层 → 独立领域 Service/Repository → HTTP/OpenAPI → 真实 MySQL”的路径持续有效，fresh authorization 与 selected-store 双重校验可直接复用。当前无外部阻塞，主要风险是本轮若同时展开完整订单状态机会过大，且 generated `active_table_id` 容易被 ORM 误写。调整为本轮只交付两个紧密项：区域/桌台管理与开台/关台纵向切片；Repository 使用显式字段排除生成列，并以数据库唯一键兜底并发开台。下一优先级是完成该切片三层测试与 OpenAPI，再在后续轮次实现订单创建、挂单、加菜、退菜和状态机。
- Iteration 12 当前检查点：订单创建坚持先完成纯定价 Service，再实现两阶段幂等（短事务 claim 可见 lease，完成事务原子写 aggregate/event/result）。真实 MySQL 暴露了 `DATETIME` 与进程时区混用会误判 lease 的测试风险，fixture 已改用数据库 `UTC_TIMESTAMP(3)` 推导时间。下一步只接 HTTP/API/cmd 并补协议测试，再升级 OpenAPI 0.9.0；不扩大到挂单、加菜、退菜或状态机。
- Iteration 13 当前检查点：HTTP 层保持薄映射，权限、selected-store 与请求规范化继续由 Service 权威校验；幂等头同时进入 GoFrame DTO 元数据与 Service 二次校验，避免运行时和 OpenAPI 契约分叉。下一步定义显式订单 OpenAPI schemas、升级 0.9.0，并运行真实 MySQL、API/root verify、ref/operationId 与 diff 全套验证。
- Iteration 14 检查点：订单创建从不可变 publication 定价到原子持久化、HTTP 和静态契约已形成完整纵向切片。全量验证首次发现 `make test-integration` 尚未包含 order package，已修正并重新执行完整精确命令。桌台与点餐总 checklist 仍不勾选；下一优先级是设计挂单/加菜/退菜和订单状态机，并继续以事务锁行和 append-only 事件驱动纵向交付。
- 发现历史硬编码远程数据库凭据，已从当前工作区移除；对应密码必须在服务器端轮换并检查访问日志。
- Goose v3.26 与 GoFrame v2.7.1 的 OpenTelemetry 不兼容，固定 Goose v3.10.0，与 otel v1.14.0 对齐。
- DAO/DO/entity 必须由 GoFrame CLI 生成，不手写。
- 第三方在线支付和团购券属于后续阶段，不纳入本阶段。
