// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

// https://astro.build/config
export default defineConfig({
	// 固定 4321，避免和收银前端 Vite 默认端口 9245 冲突。
	// 不自动打开浏览器，以免在桌面端开发时抢占 Wails 窗口焦点。
	server: {
		port: 4321,
		host: '127.0.0.1',
		open: false,
	},
	preview: {
		port: 4321,
		host: '127.0.0.1',
		open: false,
	},
	integrations: [
		starlight({
			title: 'Nova POS 文档',
			description: 'Nova POS 收银系统的中文文档，覆盖产品、架构、开发与收银桌面端。',
			defaultLocale: 'root',
			locales: {
				root: {
					label: '简体中文',
					lang: 'zh-CN',
				},
			},
			sidebar: [
				{
					label: '入门',
					items: [
						{ label: '项目简介', slug: 'getting-started/intro' },
						{ label: '开发环境', slug: 'getting-started/environment' },
						{ label: '如何运行', slug: 'getting-started/running' },
						{ label: '如何维护文档', slug: 'getting-started/maintain-docs' },
					],
				},
				{
					label: '产品',
					items: [
						{ label: '产品概述', slug: 'product/overview' },
						{ label: '产品需求', slug: 'product/requirements' },
						{ label: '实施路线图', slug: 'product/roadmap' },
						{ label: '页面统一规划', slug: 'product/page-plan' },
						{ label: '计划清单', slug: 'product/checklist' },
						{ label: '扫码下单自动开单', slug: 'product/scan-order' },
						{ label: '断网、断电与重启恢复', slug: 'product/offline-resilience' },
					],
				},
				{
					label: '架构',
					items: [
						{ label: '架构基线', slug: 'architecture/overview' },
						{ label: '领域模型', slug: 'architecture/domain-model' },
						{ label: 'MCP 集成', slug: 'architecture/mcp' },
					],
				},
				{
					label: '开发',
					items: [
						{ label: '云端数据库', slug: 'development/database' },
						{ label: 'API 契约', slug: 'development/api' },
						{ label: '代码规范', slug: 'development/code-standards' },
					],
				},
				{
					label: '收银桌面端',
					items: [
						{ label: '启动与构建', slug: 'desktop/getting-started' },
						{ label: '打包与版本发布', slug: 'desktop/release' },
						{ label: '前端说明', slug: 'desktop/frontend' },
						{ label: 'Loading 与 v-loading', slug: 'desktop/loading' },
						{ label: 'DsDialog 对话框', slug: 'desktop/dialog' },
						{ label: '表格与分页', slug: 'desktop/table' },
						{ label: 'Message 消息提示', slug: 'desktop/message' },
						{ label: '路由切换过渡', slug: 'desktop/route-transition' },
						{ label: '顶栏页面标题', slug: 'desktop/page-title' },
						{ label: '设计系统', slug: 'desktop/design-system' },
						{ label: '主题', slug: 'desktop/themes' },
					],
				},
				{
					label: '集成',
					items: [
						{ label: '第三方平台接入', slug: 'integrations/platform-access' },
						{ label: '对象存储与云打印机', slug: 'integrations/storage-and-printer' },
						{ label: '微信支付对接', slug: 'integrations/wechat-pay' },
						{ label: '微信消息推送', slug: 'integrations/wechat-push' },
					],
				},
			],
		}),
	],
});
