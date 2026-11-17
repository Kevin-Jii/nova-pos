// Package swaggerui 提供不依赖外部 CDN 的 API 文档页面资源。
package swaggerui

import _ "embed"

// RedocJavaScript 固定使用 Redoc 2.5.1，避免外部 CDN 不可访问或 latest 版本变化导致空白页。
//
//go:embed redoc.standalone.js
var RedocJavaScript []byte

// Template 是 GoFrame Swagger 页面模板，其中 OpenAPI 地址由框架替换。
const Template = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Nova POS API 文档</title>
  <style>body { margin: 0; padding: 0; }</style>
</head>
<body>
  <redoc spec-url="{SwaggerUIDocUrl}" show-object-schema-examples="true"></redoc>
  <script src="/swagger-assets/redoc.standalone.js"></script>
</body>
</html>`
