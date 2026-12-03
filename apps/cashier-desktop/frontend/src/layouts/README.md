完整的前端与设计系统说明见文档站 http://localhost:4321/desktop/frontend/ （在仓库根目录执行 `make docs-dev` 或 `make desktop-dev`）。

# layouts

后续新建的页面布局放在这里（例如管理壳、收银壳）。

现有页面仍在 `src/App.vue` 与 `src/components/`，不要把旧页面大规模搬迁到此目录。新布局请使用 `ds-root` 与 `@/design-system/components`。
