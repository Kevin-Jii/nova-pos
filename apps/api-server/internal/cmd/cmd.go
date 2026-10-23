package cmd

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"api-server/internal/controller/hello"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "start http server",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			s := g.Server()
			s.Group("/", func(group *ghttp.RouterGroup) {
				group.Middleware(ghttp.MiddlewareHandlerResponse)
				group.Bind(
					hello.NewV1(),
				)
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
