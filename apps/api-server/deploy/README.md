# Nova POS API 部署到 tower.usove.online

把 api-server 部署到服务器 47.120.27.64，与 Tower 管理后台共用域名 `tower.usove.online`：
nginx 按路径分流，`/nova/pos/` 反代到本机运行的 api-server（12048），其余路径仍是 Tower 后台。
部署后小程序体验版、微信消息推送、微信支付回调共用这个公网入口。

## 前置确认

- 服务器架构：`uname -m` 为 `x86_64` 用默认 amd64；为 `aarch64` 时构建加 `GOARCH=arm64`。
- 数据库是远程 MySQL，服务器与 Mac 连同一个库：迁移仍在 Mac 上跑 `go run ./cmd/migrate up`，服务器端不需要再跑一遍。
- 云安全组只放行 80/443，**不要**对公网放行 12048。

## 首次部署（服务器上执行）

```bash
mkdir -p /opt/nova-pos
# systemd 服务
cp deploy/nova-pos-api.service /etc/systemd/system/
systemctl daemon-reload
systemctl enable nova-pos-api
```

把 Mac 上 `apps/api-server/` 的两个凭据文件拷到服务器同一目录（不进 git，手动 scp）：

```bash
scp apps/api-server/.env apps/api-server/.env.rustfs root@47.120.27.64:/opt/nova-pos/
```

`.env` 从当前工作目录加载（systemd 的 WorkingDirectory 已指向该目录），服务器与 Mac 用同一份配置即可，端口默认 12048。

nginx：把 `deploy/nginx-location.conf` 的 location 块加进 tower.usove.online 的 `server {}` 块，然后：

```bash
nginx -t && nginx -s reload
```

## 构建与发布（Mac 上执行）

```bash
cd apps/api-server
./deploy/deploy.sh        # 交叉编译 + 同步 + 备份旧二进制 + 重启服务
```

回滚：服务器上 `cd /opt/nova-pos && cp api-server.bak api-server && systemctl restart nova-pos-api`。

## 验证

```bash
# 服务器日志：应看到数据库连接成功、监听 12048
journalctl -u nova-pos-api -n 50 --no-pager
# 公网接口：应返回 JSON（返回 Tower 后台 HTML 或 405 说明 nginx 分流没生效）
curl -X POST https://tower.usove.online/nova/pos/v1/public/tables/resolve -H 'Content-Type: application/json' -d '{"qrToken":"x"}'
```

## 小程序侧（部署验证通过后）

1. mp.weixin.qq.com → 开发管理 → 开发设置 → 服务器域名：request 合法域名添加 `https://tower.usove.online`。
2. 小程序 `config/env.ts` 的 trial 已指向 `https://tower.usove.online`，重新上传并选为体验版，扫桌台列表里的体验版桌码联调。
3. 微信消息推送两个后台可重新提交服务器配置，URL 用 `https://tower.usove.online/nova/pos/v1/wechat/push/...`（旧 `/api/v1` 前缀作废）。

## 注意

- 本地（Mac）与服务器双实例并行期间连的是同一个库，收银台仍连本地实例不受影响；库存次日自动补满任务两边都会跑，按日幂等、不会重复补满。
- 公开解析接口的 IP 限流在 nginx 之后取的是转发头，上线后观察限流是否按真实 IP 生效（异常时查 `journalctl` 与接口返回码 10009）。
