package cmd

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"api-server/internal/bootstrap"
	"api-server/internal/cmd/swaggerui"
	adminController "api-server/internal/controller/admin"
	appReleaseController "api-server/internal/controller/apprelease"
	authController "api-server/internal/controller/auth"
	catalogController "api-server/internal/controller/catalog"
	dictionaryController "api-server/internal/controller/dictionary"
	diningController "api-server/internal/controller/dining"
	financeController "api-server/internal/controller/finance"
	notifyController "api-server/internal/controller/notify"
	orderController "api-server/internal/controller/order"
	platformController "api-server/internal/controller/platform"
	platformCatalogController "api-server/internal/controller/platformcatalog"
	platformDiningController "api-server/internal/controller/platformdining"
	platformOrderController "api-server/internal/controller/platformorder"
	printerController "api-server/internal/controller/printer"
	storageController "api-server/internal/controller/storage"
	storeController "api-server/internal/controller/store"
	"api-server/internal/controller/system"
	"api-server/internal/pkg/xpyun"
	catalogService "api-server/internal/service/catalog"
	diningService "api-server/internal/service/dining"
	financeService "api-server/internal/service/finance"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"
	"api-server/internal/service/notify"
	orderService "api-server/internal/service/order"
	printerService "api-server/internal/service/printer"
	storageService "api-server/internal/service/storage"
	storeService "api-server/internal/service/store"
	"api-server/internal/service/wechatmini"
	"api-server/internal/service/wechatpush"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "启动 HTTP 服务",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			var (
				authConfig           bootstrap.AuthConfig
				tokens               *identity.TokenManager
				platformTokens       *identity.TokenManager
				repository           = identity.NewMySQLRepository()
				authService          *identity.AuthenticationService
				platformAuthService  *identity.PlatformAuthenticationService
				platformManagement   *identity.PlatformManagementService
				authorizationService *identity.AuthorizationService
				userManagement       *identity.UserManagementService
				roleManagement       *identity.RoleManagementService
				departmentManagement *identity.DepartmentManagementService
				dictionaryManagement *identity.DictionaryManagementService
				catalog              *catalogService.Service
				dining               *diningService.Service
				finance              *financeService.Service
				orders               *orderService.Service
				stores               *storeService.Service
				printerConfig        *printerService.Service
				rustfsService        *storageService.RustFSService
				xpyunClient          *xpyun.Client
			)
			if authConfig, err = bootstrap.LoadAuthConfig(ctx); err != nil {
				return err
			}
			if tokens, err = identity.NewTokenManager(authConfig.Issuer, authConfig.Audience, authConfig.Secret, authConfig.AccessTTL); err != nil {
				return err
			}
			if platformTokens, err = identity.NewTokenManager(authConfig.Issuer, authConfig.PlatformAudience, authConfig.Secret, authConfig.AccessTTL); err != nil {
				return err
			}
			if authorizationService, err = identity.NewAuthorizationService(repository); err != nil {
				return err
			}
			if authService, err = identity.NewAuthenticationService(repository, tokens, authConfig.RefreshTTL, repository); err != nil {
				return err
			}
			if platformAuthService, err = identity.NewPlatformAuthenticationService(repository, platformTokens, authConfig.RefreshTTL); err != nil {
				return err
			}
			if platformManagement, err = identity.NewPlatformManagementService(repository); err != nil {
				return err
			}
			var menuCatalog *identity.MenuCatalogService
			if menuCatalog, err = identity.NewMenuCatalogService(identity.NewMenuCatalogMySQLRepository()); err != nil {
				return err
			}
			if userManagement, err = identity.NewUserManagementService(repository, authorizationService); err != nil {
				return err
			}
			if roleManagement, err = identity.NewRoleManagementService(repository, authorizationService); err != nil {
				return err
			}
			if departmentManagement, err = identity.NewDepartmentManagementService(repository, authorizationService); err != nil {
				return err
			}
			if dictionaryManagement, err = identity.NewDictionaryManagementService(repository, authorizationService); err != nil {
				return err
			}
			if catalog, err = catalogService.NewService(catalogService.NewMySQLRepository(), authorizationService); err != nil {
				return err
			}
			// 库存次日自动补满后台任务：启动先补一轮，之后每 15 分钟检查跨日到期项。
			catalogService.StartAutoRefillJob(ctx, catalog)
			if dining, err = diningService.NewService(diningService.NewMySQLRepository(), authorizationService); err != nil {
				return err
			}
			// 平台小程序码：配置了小程序凭据（NOVA_WX_MINI_*）时注入微信服务端接口客户端，
			// 桌台页才能生成可直接打开小程序的桌码；未配置时其余功能不受影响。
			if miniConfig := bootstrap.LoadWechatMiniConfig(); miniConfig.Configured() {
				miniClient, miniErr := wechatmini.NewClient(wechatmini.Config{AppID: miniConfig.AppID, Secret: miniConfig.Secret, EnvVersion: miniConfig.EnvVersion, LaunchPage: miniConfig.LaunchPage})
				if miniErr != nil {
					return miniErr
				}
				dining.SetMiniCodeProvider(miniClient)
				authController.SetWechatOpenidProvider(miniClient)
			}
			if finance, err = financeService.NewService(financeService.NewMySQLRepository(), authorizationService); err != nil {
				return err
			}
			// 支付配置加密主密钥（NOVA_PAY_SECRET_KEY）：注入后 finance 才能保存/读取
			// 租户的 APIv3 密钥密文；未配置时支付配置接口拒绝保存密钥。
			if paySecretKey, payErr := bootstrap.LoadPaySecretKey(); payErr != nil {
				return payErr
			} else if paySecretKey != nil {
				var secretBox *financeService.SecretBox
				if secretBox, err = financeService.NewSecretBox(paySecretKey); err != nil {
					return err
				}
				finance.SetSecretBox(secretBox)
			}
			// 微信支付查单补偿：回调丢失时主动查单入账，超时未付自动关单。
			financeService.StartWechatPayReconcileJob(ctx, finance)
			if orders, err = orderService.NewService(orderService.NewMySQLRepository(), authorizationService); err != nil {
				return err
			}
			if stores, err = storeService.NewService(storeService.NewMySQLRepository(), authorizationService); err != nil {
				return err
			}
			// RustFS 对象存储（移植自 tower-go）：未启用时跳过；初始化失败不阻断收银主流程，
			// 仅让对象存储接口以未启用状态响应，便于部署后排查配置。
			if rustfsConfig := bootstrap.LoadRustFSConfig(); rustfsConfig.Enabled {
				if rustfsService, err = storageService.NewRustFSServiceWithNotify(rustfsConfig.Endpoint, rustfsConfig.AccessKey, rustfsConfig.SecretKey, rustfsConfig.Bucket, rustfsConfig.NotifyBucket, rustfsConfig.PublicBaseURL, rustfsConfig.UseSSL); err != nil {
					g.Log().Warningf(ctx, "RustFS 初始化失败，对象存储接口将不可用: %v", err)
					rustfsService = nil
					err = nil
				}
			}
			// 芯烨云打印机（移植自 tower-go 的 pkg/xpyun）：未配置 XPYUN_USER 时跳过。
			if xpyunConfig := bootstrap.LoadXpyunConfig(); xpyunConfig.User != "" {
				xpyunClient = xpyun.NewClientWithBaseURL(xpyunConfig.User, xpyunConfig.UserKey, xpyunConfig.BaseURL)
			}
			// 打印机配置服务：gateway 为芯烨云语义适配（未配置时为 nil，仅本地配置可用）。
			var printerGateway printerService.Gateway
			if xpyunClient != nil {
				printerGateway = printerService.NewXpyunGateway(xpyunClient)
			}
			if printerConfig, err = printerService.NewService(printerService.NewMySQLRepository(), printerGateway, authorizationService); err != nil {
				return err
			}
			// 自动打印触发：订单确认出后厨单、支付入账出前台小票（开关在门店打印设置里）。
			orders.SetPrintNotifier(printerConfig)
			finance.SetPrintNotifier(printerConfig)
			orders.SetReturnRefundNotifier(finance)
			// 事件中心：业务变更主动推送收银台（SSE），替代前端轮询刷新楼面。
			eventHub := notify.NewHub()
			orders.SetEventHub(eventHub)
			finance.SetEventHub(eventHub)
			dining.SetEventHub(eventHub)

			// 端口与接口根路径走 .env（NOVA_SERVER_PORT / NOVA_API_PREFIX / NOVA_API_VERSION）。
			apiConfig := bootstrap.LoadAPIConfig()
			s := g.Server()
			s.SetPort(apiConfig.Port)
			finance.SetAPIBasePath(apiConfig.BasePath())
			// SIGINT 和 SIGTERM 由 GoFrame 停掉监听并等待在途请求。10 秒后未完成的请求会被切断。
			if err = s.SetConfigWithMap(g.Map{"gracefulShutdownTimeout": 10}); err != nil {
				return err
			}
			// API 文档资源随二进制发布，避免外部 CDN 不可用时 Swagger 显示空白页。
			s.SetSwaggerUITemplate(swaggerui.Template)
			s.BindHandler("GET:/swagger-assets/redoc.standalone.js", func(r *ghttp.Request) {
				r.Response.Header().Set("Content-Type", "application/javascript; charset=utf-8")
				r.Response.Write(swaggerui.RedocJavaScript)
			})
			// 先注册的中间件在最外层：RequestContext → AccessLog → HandlerResponse → Deadline → Controller。
			s.Use(appMiddleware.Global()...)
			s.Group(apiConfig.Prefix, func(apiGroup *ghttp.RouterGroup) {
				apiGroup.Group("/"+apiConfig.Version, func(group *ghttp.RouterGroup) {
					group.Bind(system.NewV1(), authController.NewPublicV1(authService), authController.NewPublicWechatV1(), platformController.NewPublicV1(platformAuthService), financeController.NewPublicV1(finance), diningController.NewPublicV1(dining), catalogController.NewPublicV1(catalog), orderController.NewPublicV1(orders, dining, printerConfig))
					group.Group("/", func(protected *ghttp.RouterGroup) {
						protected.Middleware(appMiddleware.Authenticator(authService))
						protected.GET("/stores/:storeId/events", notifyController.EventsHandler(eventHub, authorizationService))
						protected.Bind(authController.NewProtectedV1(authService, authorizationService), adminController.NewV1(userManagement, roleManagement, departmentManagement, dictionaryManagement), dictionaryController.NewV1(dictionaryManagement), catalogController.NewV1(catalog), diningController.NewV1(dining), financeController.NewV1(finance), orderController.NewV1(orders, orderController.FinanceCashPayer(finance)), storeController.NewV1(stores), storageController.NewV1(rustfsService), printerController.NewV1WithService(xpyunClient, printerConfig))
					})
					group.Group("/", func(platformProtected *ghttp.RouterGroup) {
						platformProtected.Middleware(appMiddleware.PlatformAuthenticator(platformAuthService), appMiddleware.TargetTenant(platformManagement))
						platformProtected.Bind(platformController.NewProtectedV1(platformAuthService, platformManagement, roleManagement, menuCatalog, departmentManagement, dictionaryManagement), platformCatalogController.NewV1(catalog, platformManagement), platformDiningController.NewV1(dining, platformManagement), platformOrderController.NewV1(orders, platformManagement), appReleaseController.NewV1(rustfsService, eventHub))
					})
				})
			})

			// 微信支付结果通知：需要原始报文验签与微信约定的应答结构，不走统一响应信封，单独绑定。
			s.BindHandler(apiConfig.BasePath()+"/pay/wechat/notify/:tenantId", financeController.WechatNotifyHandler(finance))
			// 微信退款结果通知：同支付通知，单独绑定。
			s.BindHandler(apiConfig.BasePath()+"/pay/wechat/refund-notify/:tenantId", financeController.WechatRefundNotifyHandler(finance))

			// 微信消息推送（小程序/公众号）：原始报文验签解密，不走统一响应信封，单独绑定；
			// 哪个应用的 Token/EncodingAESKey 配置齐全就注册哪个，配置格式错误直接阻止启动。
			pushConfig := bootstrap.LoadWechatPushConfig()
			pushDispatcher := wechatpush.NewDispatcher()
			for _, pushApp := range []struct {
				path string
				name string
				cfg  bootstrap.WechatPushApp
			}{
				{path: apiConfig.BasePath() + "/wechat/push/miniprogram", name: "miniprogram", cfg: pushConfig.MiniProgram},
				{path: apiConfig.BasePath() + "/wechat/push/official-account", name: "official-account", cfg: pushConfig.OfficialAccount},
			} {
				if !pushApp.cfg.Configured() {
					continue
				}
				pushCryptor, cryptErr := wechatpush.NewCryptor(wechatpush.AppConfig{AppID: pushApp.cfg.AppID, Token: pushApp.cfg.Token, EncodingAESKey: pushApp.cfg.EncodingAESKey})
				if cryptErr != nil {
					return fmt.Errorf("微信消息推送 %s 配置无效：%w", pushApp.name, cryptErr)
				}
				s.BindHandler(pushApp.path, wechatpush.Handler(pushApp.name, pushCryptor, pushDispatcher))
			}

			// MCP 挂载在同一个 GoFrame HTTP 服务上，使本地 AI 客户端无需新增进程即可检查云端 API。
			s.BindHandler("/mcp", ghttp.WrapH(newMCPServer()))
			s.Run()
			return g.DB().Close(ctx)
		},
	}
)

// newMCPServer 创建带 health_check 与加法探测工具的 MCP HTTP 服务。
func newMCPServer() *server.StreamableHTTPServer {
	mcpServer := server.NewMCPServer(
		"Nova POS GoFrame API",
		"0.1.0",
	)

	mcpServer.AddTool(mcp.NewTool(
		"health_check",
		mcp.WithDescription("检查 Nova POS GoFrame API 服务状态。"),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return mcp.NewToolResultText("Nova POS API 运行正常"), nil
	})

	mcpServer.AddTool(mcp.NewTool(
		"add",
		mcp.WithDescription("将两个数字相加，用于验证 MCP 连接。"),
		mcp.WithNumber("a", mcp.Required(), mcp.Description("第一个数字")),
		mcp.WithNumber("b", mcp.Required(), mcp.Description("第二个数字")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		a, err := request.RequireFloat("a")
		if err != nil {
			return mcp.NewToolResultError("参数 a 无效：" + err.Error()), nil
		}
		b, err := request.RequireFloat("b")
		if err != nil {
			return mcp.NewToolResultError("参数 b 无效：" + err.Error()), nil
		}
		return mcp.NewToolResultText(fmt.Sprintf("%v + %v = %v", a, b, a+b)), nil
	})

	return server.NewStreamableHTTPServer(mcpServer)
}
