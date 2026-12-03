# Nova POS 收银台

Wails v3 + Vue 3 收银台桌面应用。项目配置在 `build/config.yml` 和根目录 `Taskfile.yml`。

完整说明已迁至文档站，请在文档站维护，不要在本文件继续增补正文。

- 启动与构建：http://localhost:4321/desktop/getting-started/
- 前端说明：http://localhost:4321/desktop/frontend/
- 启动文档站：在仓库根目录执行 `make desktop-dev` 或 `make docs-dev`

推荐在仓库根目录使用 `make desktop-dev`：它会同时启动文档站（http://localhost:4321）和本目录的 `wails3 dev`。直接运行 `wails3 dev` 仍然可用，但不会自动打开文档站。

## 实时开发

在本目录运行：

```
wails3 dev
```

这会启动 Vite 开发服务器（默认端口 9245），并对前端和 Go 代码提供热重载。

## 构建

生产包构建：

```
wails3 build
```

构建产物在 `bin/`。如需打包安装包，使用 `wails3 package`。

绑定生成：

```
wails3 generate bindings
```

生成结果在 `frontend/bindings/`。
