# Nova POS 前端

收银桌面端的 Vue 3 + TypeScript + Vite 界面，和 Wails v3 一起运行。

完整说明已迁至 Nova POS 文档站，请在文档站维护，不要在本文件继续增补正文。

- 前端说明：http://localhost:4321/desktop/frontend/
- Loading 与 `v-loading`：http://localhost:4321/desktop/loading/
- `DsDialog`：http://localhost:4321/desktop/dialog/
- 表格与分页：http://localhost:4321/desktop/table/
- Message 与 `$message`：http://localhost:4321/desktop/message/
- 路由 GSAP 过渡：http://localhost:4321/desktop/route-transition/
- 顶栏页面标题：http://localhost:4321/desktop/page-title/
- 设计系统：http://localhost:4321/desktop/design-system/

启动文档站：在仓库根目录执行 `make desktop-dev` 或 `make docs-dev`，然后打开 http://localhost:4321。

只跑前端时：

```bash
cd apps/cashier-desktop/frontend && pnpm dev
```

默认开发端口是 9245。这条命令不会启动文档站，需要时请另开终端执行 `make docs-dev`。
