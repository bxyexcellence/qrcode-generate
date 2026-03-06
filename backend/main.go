package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"qrcode-generate/config"
	"qrcode-generate/handlers"
	"qrcode-generate/middleware"
	"qrcode-generate/models"
	"qrcode-generate/services"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化数据库
	if err := models.InitDB(); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// 初始化默认管理员账户
	if err := services.InitDefaultAdmin(); err != nil {
		log.Printf("Warning: Failed to initialize default admin account: %v", err)
	} else {
		log.Println("Default admin account initialized (username: admin, password: admin)")
	}

	// 创建Gin路由
	r := gin.Default()

	cfg := config.LoadConfig()

	// 配置CORS：开发环境需要（前后端不同域），生产环境不需要（同域）
	if cfg.Env == "development" {
		r.Use(cors.New(cors.Config{
			AllowOrigins:     []string{"http://localhost:3000"}, // 开发环境允许前端端口
			AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
			ExposeHeaders:    []string{"Content-Length", "Content-Disposition", "Content-Type"},
			AllowCredentials: true,
		}))
		log.Println("CORS enabled for development environment")
	} else {
		// 生产环境也启用CORS，但只允许同源
		r.Use(cors.New(cors.Config{
			AllowOrigins:     []string{"*"}, // 生产环境可以根据需要限制
			AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
			ExposeHeaders:    []string{"Content-Length", "Content-Disposition", "Content-Type"},
			AllowCredentials: true,
		}))
		log.Println("CORS enabled for production environment")
	}

	// API路由
	api := r.Group("/api")
	{
		// 认证相关路由（不需要认证）
		auth := api.Group("/auth")
		{
			auth.POST("/login", handlers.Login)
			auth.POST("/register", handlers.Register)
		}

		// 二维码图片路由（不需要认证，因为图片本身不包含敏感信息）
		api.GET("/qrcodes/:id/image", handlers.GetQRCodeImage)

		// 需要认证的路由
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.GET("/user", handlers.GetCurrentUser)
			protected.POST("/upload", handlers.UploadExcel)
			protected.POST("/qrcodes", handlers.CreateQRCode)
			protected.GET("/qrcodes", handlers.GetQRCodeList)
			protected.GET("/qrcodes/export", handlers.ExportQRCodes)
			protected.DELETE("/qrcodes/:id", handlers.DeleteQRCode)
			protected.DELETE("/qrcodes/batch", handlers.BatchDeleteQRCodes)

			// 需要管理员权限的路由
			admin := protected.Group("")
			admin.Use(middleware.AdminMiddleware())
			{
				admin.GET("/users", handlers.GetUserList)
				admin.POST("/users", handlers.CreateUser)
				admin.DELETE("/users/:id", handlers.DeleteUser)
				admin.PUT("/users/:id/status", handlers.UpdateUserStatus)
			}

			// 用户编辑接口（普通用户和管理员都可以使用）
			protected.PUT("/users/:id", handlers.UpdateUser)
		}
	}

	// 静态文件服务 - 仅在生产环境启用（开发环境前端独立运行）
	// React 构建产物结构: build/
	//   - index.html
	//   - static/ (JS, CSS 等)
	//   - 其他文件 (favicon.ico, manifest.json 等)
	if cfg.Env == "production" {
		staticDir := "./static"

		// 检查静态文件目录是否存在
		if _, err := os.Stat(staticDir); os.IsNotExist(err) {
			log.Printf("Warning: Static directory %s does not exist. Frontend files not served.", staticDir)
		} else {
			// 服务 React 构建产物中的 static 目录（JS、CSS 等资源）
			r.Static("/static", filepath.Join(staticDir, "static"))

			// 服务前端根目录的静态资源（如 favicon.ico 等）
			// 这些文件在 React 构建后位于 build/ 根目录
			r.StaticFile("/favicon.ico", filepath.Join(staticDir, "favicon.ico"))
			r.StaticFile("/logo192.png", filepath.Join(staticDir, "logo192.png"))
			r.StaticFile("/logo512.png", filepath.Join(staticDir, "logo512.png"))
			r.StaticFile("/manifest.json", filepath.Join(staticDir, "manifest.json"))
			r.StaticFile("/robots.txt", filepath.Join(staticDir, "robots.txt"))

			// SPA路由回退 - 所有非API路由返回index.html（支持React Router）
			r.NoRoute(func(c *gin.Context) {
				// 如果请求的是API路径，返回404
				if strings.HasPrefix(c.Request.URL.Path, "/api") {
					c.JSON(http.StatusNotFound, gin.H{"error": "API endpoint not found"})
					return
				}
				// 否则返回前端index.html（React Router会处理路由）
				c.File(filepath.Join(staticDir, "index.html"))
			})

			log.Println("Static file serving enabled for production environment")
		}
	} else {
		log.Println("Static file serving disabled for development environment (frontend runs separately)")
	}

	log.Printf("Server starting on port %s (environment: %s)", cfg.ServerPort, cfg.Env)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
