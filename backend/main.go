package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/yuwangi/mongodb-read-service/db"
	_ "github.com/yuwangi/mongodb-read-service/docs" // 导入生成的 docs
	"github.com/yuwangi/mongodb-read-service/handlers"
	"github.com/yuwangi/mongodb-read-service/seed"
)

// @title MongoDB 读取服务中间件 API
// @version 1.0
// @description 这是一个高性能的 MongoDB 读取服务中间件，提供数据读取和删除功能，并内置精美的 UI 设计元数据。
// @host localhost:8207
// @BasePath /
func main() {
	// 加载环境变量
	_ = godotenv.Load()

	// 初始化数据库
	db.InitDB()

	// 填充种子数据
	seed.SeedData()

	// 设置路由器
	r := gin.Default()

	// 跨域设置
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE, UPDATE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// 路由
	api := r.Group("/api")
	{
		// C R U D 控制
		api.POST("/items", handlers.CreateItem)
		api.PUT("/items/:id", handlers.UpdateItem)
		api.POST("/items/batch", handlers.BatchCreateItems)
		api.DELETE("/items/batch", handlers.BatchDeleteItems)

		api.POST("/items/query", handlers.ReadItems)
		api.GET("/items", handlers.ReadItems)
		api.DELETE("/items/:id", handlers.DeleteItem)
	}

	// Swagger 文档路由
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 根路径重定向到 Swagger
	r.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/swagger/index.html")
	})

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "UP"})
	})

	log.Println("服务启动在端口 8207...")
	log.Println("Swagger 文档访问地址: http://localhost:8207/swagger/index.html")

	if err := r.Run(":8207"); err != nil {
		log.Fatalf("无法启动服务: %v", err)
	}
}
