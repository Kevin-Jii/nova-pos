# Nova POS 收银台

Wails v3 + Vue 3 收银台桌面应用。项目配置在 `build/config.yml` 和根目录 `Taskfile.yml`。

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

前端说明（含全局 Loading 的 JS 调用和 `v-loading` 用法）见 [frontend/README.md](frontend/README.md)。
