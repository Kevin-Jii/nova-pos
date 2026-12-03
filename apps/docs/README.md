# Nova POS 文档

本目录是 Nova POS 的 [Starlight](https://starlight.astro.build/zh-cn/getting-started/) 中文文档站，也是项目文档的唯一维护位置。

开发服务器默认监听 `http://localhost:4321`，不会自动打开浏览器。该端口与收银前端 Vite 默认端口 `9245` 错开。

## 命令

在仓库根目录：

```bash
# 安装文档站依赖
make docs-install

# 只启动文档站
make docs-dev

# 启动收银桌面端时一并启动文档站
make desktop-dev

# 构建静态站点
make docs-build
```

在本目录：

```bash
pnpm install
pnpm dev      # http://localhost:4321
pnpm build
pnpm preview
```

## 如何维护

请阅读文档站中的「如何维护文档」页面，或直接编辑 `src/content/docs/` 下的 Markdown / MDX。不要再把新的项目说明写进仓库各处的 README。
