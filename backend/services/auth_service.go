package services

import (
	"errors"
	"os"
	"qrcode-generate/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var jwtSecret = []byte(getJWTSecret())

// getJWTSecret 获取JWT密钥，优先从环境变量获取，否则使用默认值
func getJWTSecret() string {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "qrcode-generate-secret-key-change-in-production"
	}
	return secret
}

// HashPassword 使用bcrypt加密密码
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword 验证密码
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateToken 生成JWT Token
func GenerateToken(userID, username, role string) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"role":     role,
		"exp":      time.Now().Add(time.Hour * 24).Unix(), // 24小时过期
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

// ValidateToken 验证JWT Token
func ValidateToken(tokenString string) (*jwt.Token, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return token, nil
}

// GetUserFromToken 从Token中提取用户信息
func GetUserFromToken(tokenString string) (string, string, string, error) {
	token, err := ValidateToken(tokenString)
	if err != nil {
		return "", "", "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", "", "", errors.New("invalid token claims")
	}

	userID, ok := claims["user_id"].(string)
	if !ok {
		return "", "", "", errors.New("invalid user_id in token")
	}

	username, ok := claims["username"].(string)
	if !ok {
		return "", "", "", errors.New("invalid username in token")
	}

	role, ok := claims["role"].(string)
	if !ok {
		role = models.RoleUser // 默认角色
	}

	return userID, username, role, nil
}

// CreateUser 创建用户
func CreateUser(username, password string) (*models.User, error) {
	return CreateUserWithRole(username, password, models.RoleUser)
}

// CreateUserWithRole 创建用户（可指定角色）
func CreateUserWithRole(username, password, role string) (*models.User, error) {
	// 检查用户名是否已存在
	var existingUser models.User
	if err := models.DB.Where("username = ?", username).First(&existingUser).Error; err == nil {
		return nil, errors.New("username already exists")
	}

	// 验证角色
	if role != models.RoleAdmin && role != models.RoleUser {
		role = models.RoleUser
	}

	// 加密密码
	passwordHash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}

	// 生成UUID
	userID := uuid.New().String()

	user := &models.User{
		ID:           userID,
		Username:     username,
		PasswordHash: passwordHash,
		Role:         role,
		Status:       models.StatusActive,
		CreatedAt:    time.Now(),
	}

	if err := models.DB.Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

// AuthenticateUser 验证用户账号密码
func AuthenticateUser(username, password string) (*models.User, error) {
	var user models.User
	if err := models.DB.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("invalid username or password")
		}
		return nil, err
	}

	// 检查用户状态
	if user.Status == models.StatusDisabled {
		return nil, errors.New("账号已被禁用")
	}

	if !CheckPassword(password, user.PasswordHash) {
		return nil, errors.New("invalid username or password")
	}

	return &user, nil
}

// GetUserByID 根据ID获取用户
func GetUserByID(userID string) (*models.User, error) {
	var user models.User
	if err := models.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// IsAdmin 检查用户是否为管理员（包括超级管理员）
func IsAdmin(role string) bool {
	return role == models.RoleAdmin || role == models.RoleSuperAdmin
}

// GetAllUsers 获取所有用户（分页）
func GetAllUsers(page, pageSize int) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	query := models.DB.Model(&models.User{})

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// DeleteUser 删除用户
func DeleteUser(userID string) error {
	// 不能删除自己（通过检查调用者来实现）
	if err := models.DB.Where("id = ?", userID).Delete(&models.User{}).Error; err != nil {
		return err
	}
	return nil
}

// UpdateUserStatus 更新用户状态
func UpdateUserStatus(userID, status string) error {
	if status != models.StatusActive && status != models.StatusDisabled {
		return errors.New("invalid status")
	}

	if err := models.DB.Model(&models.User{}).Where("id = ?", userID).Update("status", status).Error; err != nil {
		return err
	}
	return nil
}

// UpdateUser 更新用户信息
func UpdateUser(userID string, updates map[string]interface{}) error {
	// 如果更新密码，需要加密
	if password, ok := updates["password"].(string); ok && password != "" {
		passwordHash, err := HashPassword(password)
		if err != nil {
			return err
		}
		updates["password_hash"] = passwordHash
		delete(updates, "password")
	}

	// 如果更新用户名，需要检查是否已存在
	if username, ok := updates["username"].(string); ok && username != "" {
		var existingUser models.User
		if err := models.DB.Where("username = ? AND id != ?", username, userID).First(&existingUser).Error; err == nil {
			return errors.New("username already exists")
		}
	}

	// 验证角色（不允许设置为super_admin，只能通过系统初始化）
	if role, ok := updates["role"].(string); ok {
		if role != models.RoleAdmin && role != models.RoleUser {
			return errors.New("invalid role")
		}
	}

	if err := models.DB.Model(&models.User{}).Where("id = ?", userID).Updates(updates).Error; err != nil {
		return err
	}
	return nil
}

// InitDefaultAdmin 初始化默认管理员账户
func InitDefaultAdmin() error {
	username := "admin"
	password := "admin"

	// 检查是否已存在admin用户
	var existingUser models.User
	err := models.DB.Where("username = ?", username).First(&existingUser).Error

	if err == nil {
		// 用户已存在，确保角色是super_admin
		if existingUser.Role != models.RoleSuperAdmin {
			if err := models.DB.Model(&existingUser).Updates(map[string]interface{}{
				"role":   models.RoleSuperAdmin,
				"status": models.StatusActive,
			}).Error; err != nil {
				return err
			}
			// 更新密码（以防需要重置）
			passwordHash, err := HashPassword(password)
			if err != nil {
				return err
			}
			if err := models.DB.Model(&existingUser).Update("password_hash", passwordHash).Error; err != nil {
				return err
			}
		}
		return nil
	}

	// 用户不存在，创建管理员账户
	if err != gorm.ErrRecordNotFound {
		return err
	}

	// 加密密码
	passwordHash, err := HashPassword(password)
	if err != nil {
		return err
	}

	// 生成UUID
	userID := uuid.New().String()

	adminUser := &models.User{
		ID:           userID,
		Username:     username,
		PasswordHash: passwordHash,
		Role:         models.RoleSuperAdmin,
		Status:       models.StatusActive,
		CreatedAt:    time.Now(),
	}

	if err := models.DB.Create(adminUser).Error; err != nil {
		return err
	}

	return nil
}
