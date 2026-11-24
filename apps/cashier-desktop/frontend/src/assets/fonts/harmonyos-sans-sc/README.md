# HarmonyOS Sans SC

本目录打包的是未修改的官方 **HarmonyOS Sans SC** 可变字体，供 Nova POS 收银桌面端嵌入使用。

## 来源

- 官方仓库（OpenHarmony / 华为）：https://gitee.com/openharmony/global_system_resources
- 文件路径：`fonts/HarmonyOS_Sans_SC.ttf`
- 版本标签：`OpenHarmony-v6.0-Release`
- GitHub 官方镜像中同一路径有相同 LFS 指针（oid 与下方 SHA-256 一致），但 GitHub 已不再提供 LFS 对象，因此从 Gitee 官方仓库下载。
- 设计资源说明：https://developer.huawei.com/consumer/cn/design/resource-V1/
- 字体介绍：https://developer.huawei.com/consumer/cn/doc/doccenter-ux-design/font-0000001828772001

## 文件

| 文件 | 说明 |
| --- | --- |
| `HarmonyOS_Sans_SC.ttf` | 官方可变字体，字族名 HarmonyOS Sans SC / 鸿蒙黑体，未做任何修改 |
| `LICENSE_Fonts` | 官方 HarmonyOS Sans Fonts License Agreement 原文 |

SHA-256（`HarmonyOS_Sans_SC.ttf`）：

```
8978e05044e7089ad6a9de38c505c8148305607983487435a916d2610700a7ca
```

大小：20,617,156 字节。

## 字重

官方 `wght` 轴范围为 40–900。已命名实例：

| 实例 | wght |
| --- | --- |
| Thin | 100 |
| UltraLight | 173 |
| Light | 247 |
| Regular | 400 |
| Medium | 500 |
| SemiBold | 603 |
| Bold | 706 |
| Heavy | 772 |
| Black | 844 |

与 Inter 对齐时使用 CSS `font-weight: 400 / 500 / 600 / 700`，由可变字体轴插值（SemiBold / Bold 官方实例为 603 / 706）。官方静态包通常只有 Thin / Light / Regular / Medium / Bold / Black，没有单独的 600 静态文件；本可变字体已覆盖 600。

## 授权摘要

Copyright 2021 Huawei Device Co., Ltd. 完整条款见 `LICENSE_Fonts`。

允许在本软件中使用、复制、嵌入、捆绑并未经修改地再分发该字体（不可单独作为字体产品分发或出售）。必须：

1. 在软件中显著注明使用了 HarmonyOS Sans Fonts；
2. 不得修改字体文件或其组件；
3. 不得将字体作为独立字体产品再分发或出售；
4. 在任何副本中保留版权声明与本协议。

本软件使用 HarmonyOS Sans Fonts。
