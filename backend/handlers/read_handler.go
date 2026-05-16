package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yuwangi/mongodb-read-service/db"
	"github.com/yuwangi/mongodb-read-service/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ReadItems godoc
// @Summary 读取数据列表
// @Description 从 MongoDB 中读取数据，支持按分类过滤和关键词搜索
// @Tags 数据服务
// @Accept  json
// @Produce  json
// @Param query body models.QueryRequest false "查询条件"
// @Success 200 {object} map[string]interface{}
// @Router /api/items/query [post]
func ReadItems(c *gin.Context) {
	var query models.QueryRequest
	if err := c.ShouldBindJSON(&query); err != nil {
		// 允许空查询
	}

	collection := db.GetCollection("items")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{}
	if query.Category != "" {
		filter["category"] = query.Category
	}
	if query.Keyword != "" {
		filter["title"] = bson.M{"$regex": primitive.Regex{Pattern: query.Keyword, Options: "i"}}
	}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取数据失败", "details": err.Error()})
		return
	}
	defer cursor.Close(ctx)

	var items []models.Item
	if err = cursor.All(ctx, &items); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "解析数据失败", "details": err.Error()})
		return
	}

	if items == nil {
		items = []models.Item{}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "读取成功",
		"data":    items,
	})
}

// DeleteItem godoc
// @Summary 删除数据
// @Description 根据 ID 删除 MongoDB 中的数据，并返回推荐的 UI 设计配置
// @Tags 数据服务
// @Accept  json
// @Produce  json
// @Param id path string true "项目 ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/items/{id} [delete]
func DeleteItem(c *gin.Context) {
	idStr := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID 格式"})
		return
	}

	collection := db.GetCollection("items")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 在删除前获取数据名称，用于 UI 提示
	var item models.Item
	_ = collection.FindOne(ctx, bson.M{"_id": objID}).Decode(&item)

	result, err := collection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败", "details": err.Error()})
		return
	}

	if result.DeletedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到指定数据"})
		return
	}

	// 返回结构化的 UI 设计参数，满足“删除提示要用 UI 设计”的后端实现
	uiConfig := gin.H{
		"modal": gin.H{
			"style":           "glass-morphism",
			"background":      "rgba(255, 255, 255, 0.05)",
			"backdrop_blur":   "12px",
			"border":          "1px solid rgba(255, 255, 255, 0.1)",
			"border_radius":   "2xl (1rem)",
			"shadow":          "2xl (0 25px 50px -12px rgba(0, 0, 0, 0.5))",
			"animation":       "scale-in-fade (duration: 300ms, ease: ease-out)",
			"primary_color":   "#ef4444 (red-500)",
			"secondary_color": "#1e293b (slate-800)",
		},
		"text": gin.H{
			"title":   "确认删除",
			"content": "您确定要删除 \"" + item.Title + "\" 吗？此操作无法撤销。",
			"confirm": "确认删除",
			"cancel":  "取消",
		},
		"toast": gin.H{
			"success_message": "数据已成功删除",
			"style":           "floating-pill",
			"bg_color":        "#10b981 (emerald-500)",
			"icon":            "check-circle",
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"code":      200,
		"message":   "删除成功",
		"item_id":   idStr,
		"ui_design": uiConfig,
	})
}
