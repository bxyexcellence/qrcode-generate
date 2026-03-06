package handlers

import (
	"net/http"
	"qrcode-generate/models"
	"qrcode-generate/services"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// GetUserList 获取用户列表
func GetUserList(c *gin.Context) {
	// 获取分页参数
	page := 1
	pageSize := 10

	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if pageSizeStr := c.Query("pageSize"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 100 {
			pageSize = ps
		}
	}

	users, total, err := services.GetAllUsers(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 隐藏密码哈希，只返回必要信息
	var userList []map[string]interface{}
	for _, user := range users {
		userList = append(userList, map[string]interface{}{
			"id":        user.ID,
			"username":  user.Username,
			"role":      user.Role,
			"status":    user.Status,
			"created_at": user.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       userList,
		"total":      total,
		"page":       page,
		"pageSize":   pageSize,
		"totalPages": (int(total) + pageSize - 1) / pageSize,
	})
}

// DeleteUser 删除用户
func DeleteUser(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户ID不能为空"})
		return
	}

	// 获取当前用户ID
	currentUserID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	// 不能删除自己
	if userID == currentUserID.(string) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能删除自己的账号"})
		return
	}

	// 检查用户是否存在
	user, err := services.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	// 不能删除admin超级管理员
	if user.Username == "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "不能删除超级管理员账号"})
		return
	}

	// 不能删除管理员（包括超级管理员）
	if user.Role == models.RoleAdmin || user.Role == models.RoleSuperAdmin {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能删除管理员账号"})
		return
	}

	if err := services.DeleteUser(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除用户失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "用户删除成功",
	})
}

// UpdateUserStatus 更新用户状态（禁用/启用）
func UpdateUserStatus(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户ID不能为空"})
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "状态不能为空"})
		return
	}

	// 验证状态值
	if req.Status != models.StatusActive && req.Status != models.StatusDisabled {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的状态值"})
		return
	}

	// 获取当前用户ID
	currentUserID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	// 不能禁用自己
	if userID == currentUserID.(string) && req.Status == models.StatusDisabled {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能禁用自己的账号"})
		return
	}

	// 检查用户是否存在
	user, err := services.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	// 不能禁用admin超级管理员
	if user.Username == "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "不能禁用超级管理员账号"})
		return
	}

	if err := services.UpdateUserStatus(userID, req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新用户状态失败"})
		return
	}

	statusText := "启用"
	if req.Status == models.StatusDisabled {
		statusText = "禁用"
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "用户" + statusText + "成功",
	})
}

// CreateUser 创建用户（管理员功能）
func CreateUser(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
		Role     string `json:"role"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名和密码不能为空"})
		return
	}

	// 验证用户名长度
	if len(strings.TrimSpace(req.Username)) < 3 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名至少需要3个字符"})
		return
	}

	// 如果没有指定角色，默认为普通用户
	role := req.Role
	if role == "" {
		role = models.RoleUser
	}

	// 验证角色
	if role != models.RoleAdmin && role != models.RoleUser {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的角色"})
		return
	}

	// 创建用户
	user, err := services.CreateUserWithRole(req.Username, req.Password, role)
	if err != nil {
		if err.Error() == "username already exists" {
			c.JSON(http.StatusConflict, gin.H{"error": "用户名已存在"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建用户失败"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "用户创建成功",
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"role":     user.Role,
		},
	})
}

// UpdateUser 更新用户信息
func UpdateUser(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户ID不能为空"})
		return
	}

	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	// 获取当前用户ID和角色
	currentUserID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
		return
	}

	currentRole, _ := c.Get("role")

	// 检查用户是否存在
	user, err := services.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	// 不能编辑admin超级管理员
	if user.Username == "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "不能编辑超级管理员账号"})
		return
	}

	// 构建更新数据
	updates := make(map[string]interface{})

	// 普通用户只能编辑自己的信息，且不能修改角色
	if !services.IsAdmin(currentRole.(string)) {
		if userID != currentUserID.(string) {
			c.JSON(http.StatusForbidden, gin.H{"error": "只能编辑自己的信息"})
			return
		}
		// 普通用户不能修改角色
		if req.Role != "" {
			c.JSON(http.StatusForbidden, gin.H{"error": "普通用户不能修改角色"})
			return
		}
	}

	// 管理员可以编辑任何用户，包括角色
	if req.Username != "" {
		// 验证用户名长度
		if len(strings.TrimSpace(req.Username)) < 3 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户名至少需要3个字符"})
			return
		}
		updates["username"] = req.Username
	}

	if req.Password != "" {
		updates["password"] = req.Password
	}

	// 只有管理员可以修改角色
	if services.IsAdmin(currentRole.(string)) && req.Role != "" {
		if req.Role != models.RoleAdmin && req.Role != models.RoleUser {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效的角色"})
			return
		}
		updates["role"] = req.Role
	}

	// 如果没有要更新的内容
	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "没有要更新的内容"})
		return
	}

	if err := services.UpdateUser(userID, updates); err != nil {
		if err.Error() == "username already exists" {
			c.JSON(http.StatusConflict, gin.H{"error": "用户名已存在"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新用户失败"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "用户更新成功",
	})
}

