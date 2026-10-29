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
	adminController "api-server/internal/controller/admin"
	authController "api-server/internal/controller/auth"
	catalogController "api-server/internal/controller/catalog"
	diningController "api-server/internal/controller/dining"
	financeController "api-server/internal/controller/finance"
	orderController "api-server/internal/controller/order"
	"api-server/internal/controller/system"
	catalogService "api-server/internal/service/catalog"
	diningService "api-server/internal/service/dining"
	financeService "api-server/internal/service/finance"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"
	orderService "api-server/internal/service/order"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "start http server",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			var (
				authConfig           bootstrap.AuthConfig
				tokens               *identity.TokenManager
				repository           = identity.NewMySQLRepository()
				authService          *identity.AuthenticationService
				authorizationService *identity.AuthorizationService
				userManagement       *identity.UserManagementService
				catalog              *catalogService.Service
				dining               *diningService.Service
				finance              *financeService.Service
				orders               *orderService.Service
			)
			if authConfig, err = bootstrap.LoadAuthConfig(ctx); err != nil {
				return err
			}
			if tokens, err = identity.NewTokenManager(authConfig.Issuer, authConfig.Audience, authConfig.Secret, authConfig.AccessTTL); err != nil {
				return err
			}
			if authorizationService, err = identity.NewAuthorizationService(repository); err != nil {
				return err
			}
			if authService, err = identity.NewAuthenticationService(repository, tokens, authConfig.RefreshTTL, repository); err != nil {
				return err
			}
			if userManagement, err = identity.NewUserManagementService(repository, authorizationService); err != nil {
				return err
			}
			if catalog, err = catalogService.NewService(catalogService.NewMySQLRepository(), authorizationService); err != nil {
				return err
			}
			if dining, err = diningService.NewService(diningService.NewMySQLRepository(), authorizationService); err != nil {
				return err
			}
			if finance, err = financeService.NewService(financeService.NewMySQLRepository(), authorizationService); err != nil {
				return err
			}
			if orders, err = orderService.NewService(orderService.NewMySQLRepository(), authorizationService); err != nil {
				return err
			}

			s := g.Server()
			s.Use(appMiddleware.RequestContext, appMiddleware.HandlerResponse)
			s.Group("/", func(group *ghttp.RouterGroup) {
				group.Bind(system.NewV1(), authController.NewPublicV1(authService))
				group.Group("/", func(protected *ghttp.RouterGroup) {
					protected.Middleware(appMiddleware.Authenticator(authService))
					protected.Bind(authController.NewProtectedV1(authService, authorizationService), adminController.NewV1(userManagement), catalogController.NewV1(catalog), diningController.NewV1(dining), financeController.NewV1(finance), orderController.NewV1(orders))
				})
			})

			// MCP is mounted on the same GoFrame HTTP server so local AI clients
			// can inspect the cloud API without introducing another process.
			s.BindHandler("/mcp", ghttp.WrapH(newMCPServer()))
			s.Run()
			return nil
		},
	}
)

func newMCPServer() *server.StreamableHTTPServer {
	mcpServer := server.NewMCPServer(
		"Nova POS GoFrame API",
		"0.1.0",
	)

	mcpServer.AddTool(mcp.NewTool(
		"health_check",
		mcp.WithDescription("Check the Nova POS GoFrame API service status."),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return mcp.NewToolResultText("Nova POS API is healthy"), nil
	})

	mcpServer.AddTool(mcp.NewTool(
		"add",
		mcp.WithDescription("Add two numbers; useful for verifying MCP connectivity."),
		mcp.WithNumber("a", mcp.Required(), mcp.Description("First number")),
		mcp.WithNumber("b", mcp.Required(), mcp.Description("Second number")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		a, err := request.RequireFloat("a")
		if err != nil {
			return mcp.NewToolResultError("invalid a: " + err.Error()), nil
		}
		b, err := request.RequireFloat("b")
		if err != nil {
			return mcp.NewToolResultError("invalid b: " + err.Error()), nil
		}
		return mcp.NewToolResultText(fmt.Sprintf("%v + %v = %v", a, b, a+b)), nil
	})

	return server.NewStreamableHTTPServer(mcpServer)
}
