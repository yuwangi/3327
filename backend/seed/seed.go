package seed

import (
	"context"
	"fmt"
	"time"

	"github.com/yuwangi/mongodb-read-service/db"
	"github.com/yuwangi/mongodb-read-service/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func SeedData() {
	collection := db.GetCollection("items")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 检查是否已有数据
	count, err := collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		fmt.Printf("检查现有数据失败: %v\n", err)
		return
	}

	if count > 0 {
		fmt.Println("数据库已有数据，跳过填充。")
		return
	}

	seedItems := []interface{}{
		models.Item{
			Title:     "MongoDB 读取服务中间件入门",
			Content:   "这是一个用于展示如何使用 Go 语言通过 MongoDB 读取数据的示例项目。",
			Category:  "技术文档",
			CreatedAt: primitive.NewDateTimeFromTime(time.Now()),
		},
		models.Item{
			Title:     "Go 语言高效编程指南",
			Content:   "利用 Gin 框架和 MongoDB 驱动程序构建高性能后端服务。",
			Category:  "开发手册",
			CreatedAt: primitive.NewDateTimeFromTime(time.Now()),
		},
		models.Item{
			Title:     "容器化部署最佳实践",
			Content:   "通过 Docker Compose 实现一键部署 MongoDB 和 Go 应用。",
			Category:  "运维指导",
			CreatedAt: primitive.NewDateTimeFromTime(time.Now()),
		},
	}

	_, err = collection.InsertMany(ctx, seedItems)
	if err != nil {
		fmt.Printf("填充种子数据失败: %v\n", err)
		return
	}

	fmt.Println("成功填充种子数据！")
}
