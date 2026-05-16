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

// CreateItem godoc
// @Summary 创建数据
// @Description 向 MongoDB 中插入单条记录
// @Tags 数据服务
// @Accept  json
// @Produce  json
// @Param item body models.Item true "新建项"
// @Success 201 {object} map[string]interface{}
// @Router /api/items [post]
func CreateItem(c *gin.Context) {
	var item models.Item
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的参数"})
		return
	}

	item.ID = primitive.NewObjectID()
	item.CreatedAt = primitive.NewDateTimeFromTime(time.Now())

	collection := db.GetCollection("items")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := collection.InsertOne(ctx, item)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"code":    201,
		"message": "创建成功",
		"data":    item,
	})
}

// UpdateItem godoc
// @Summary 更新数据
// @Description 根据 ID 更新 MongoDB 中的数据
// @Tags 数据服务
// @Accept  json
// @Produce  json
// @Param id path string true "项目 ID"
// @Param item body models.Item true "更新内容"
// @Success 200 {object} map[string]interface{}
// @Router /api/items/{id} [put]
func UpdateItem(c *gin.Context) {
	idStr := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID 格式"})
		return
	}

	var updateData models.Item
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的参数"})
		return
	}

	// Remove ID and CreatedAt so they are not updated
	updateDoc := bson.M{
		"$set": bson.M{
			"title":    updateData.Title,
			"content":  updateData.Content,
			"category": updateData.Category,
		},
	}

	collection := db.GetCollection("items")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := collection.UpdateOne(ctx, bson.M{"_id": objID}, updateDoc)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败", "details": err.Error()})
		return
	}

	if result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到指定数据"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "更新成功",
		"item_id": idStr,
	})
}

// BatchCreateItems godoc
// @Summary 批量创建数据
// @Description 批量向 MongoDB 中插入多条记录
// @Tags 数据服务
// @Accept  json
// @Produce  json
// @Param items body []models.Item true "新建项数组"
// @Success 201 {object} map[string]interface{}
// @Router /api/items/batch [post]
func BatchCreateItems(c *gin.Context) {
	var items []models.Item
	if err := c.ShouldBindJSON(&items); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的参数"})
		return
	}

	if len(items) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "数组不能为空"})
		return
	}

	var docs []interface{}
	now := primitive.NewDateTimeFromTime(time.Now())
	for i := range items {
		items[i].ID = primitive.NewObjectID()
		items[i].CreatedAt = now
		docs = append(docs, items[i])
	}

	collection := db.GetCollection("items")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := collection.InsertMany(ctx, docs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "批量创建失败", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"code":           201,
		"message":        "批量创建成功",
		"inserted_count": len(result.InsertedIDs),
	})
}

// BatchDeleteItems godoc
// @Summary 批量删除数据
// @Description 批量删除 MongoDB 中的匹配记录
// @Tags 数据服务
// @Accept  json
// @Produce  json
// @Param ids body []string true "项目 ID 数组"
// @Success 200 {object} map[string]interface{}
// @Router /api/items/batch [delete]
func BatchDeleteItems(c *gin.Context) {
	var ids []string
	if err := c.ShouldBindJSON(&ids); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的参数"})
		return
	}

	if len(ids) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID列表不能为空"})
		return
	}

	var objIDs []primitive.ObjectID
	for _, idStr := range ids {
		objID, err := primitive.ObjectIDFromHex(idStr)
		if err == nil {
			objIDs = append(objIDs, objID)
		}
	}

	if len(objIDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "没有提供有效的 ObjectID"})
		return
	}

	collection := db.GetCollection("items")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := collection.DeleteMany(ctx, bson.M{"_id": bson.M{"$in": objIDs}})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "批量删除失败", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":          200,
		"message":       "批量删除成功",
		"deleted_count": result.DeletedCount,
	})
}
