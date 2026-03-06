package services

import (
	"fmt"
	"os"
	"path/filepath"
	"qrcode-generate/config"
	"qrcode-generate/models"
	"time"

	"github.com/google/uuid"
	"github.com/skip2/go-qrcode"
	"gorm.io/gorm"
)

func GenerateQRCodeForURL(url string, platform string, creatorID string, creatorUsername string) (models.QRCode, error) {
	cfg := config.LoadConfig()
	
	// 确保目录存在
	if err := os.MkdirAll(cfg.QRCodeDir, 0755); err != nil {
		return models.QRCode{}, fmt.Errorf("failed to create qrcode directory: %w", err)
	}

	// 生成文件名（使用时间戳+URL的hash）
	filename := fmt.Sprintf("%d.png", time.Now().UnixNano())
	filePath := filepath.Join(cfg.QRCodeDir, filename)

	// 生成二维码（512x512像素，保证放大时清晰）
	err := qrcode.WriteFile(url, qrcode.Medium, 512, filePath)
	if err != nil {
		return models.QRCode{}, fmt.Errorf("failed to generate QR code: %w", err)
	}

	// 验证平台名称
	validPlatforms := map[string]bool{
		"taobao":    true,
		"pinduoduo": true,
		"kuaishou": true,
		"douyin":   true,
	}
	if !validPlatforms[platform] {
		platform = "taobao" // 默认平台
	}

	qrcode := models.QRCode{
		ID:             uuid.New().String(),
		URL:            url,
		QRCodePath:     filePath,
		Platform:       platform,
		CreatorID:      creatorID,
		CreatorUsername: creatorUsername,
		CreatedAt:      time.Now(),
	}

	// 保存到数据库
	if err := models.DB.Create(&qrcode).Error; err != nil {
		// 如果数据库保存失败，删除已生成的文件
		os.Remove(filePath)
		return models.QRCode{}, fmt.Errorf("failed to save to database: %w", err)
	}

	return qrcode, nil
}

func GetAllQRCodes(page, pageSize int, platform string) ([]models.QRCodeResponse, int64, error) {
	var qrcodes []models.QRCode
	var total int64

	// 验证平台名称，默认为taobao
	validPlatforms := map[string]bool{
		"taobao":    true,
		"pinduoduo": true,
		"kuaishou": true,
		"douyin":   true,
	}
	if !validPlatforms[platform] {
		platform = "taobao"
	}

	query := models.DB.Model(&models.QRCode{}).Where("platform = ?", platform)

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&qrcodes).Error; err != nil {
		return nil, 0, err
	}

	var responses []models.QRCodeResponse
	for _, qr := range qrcodes {
		responses = append(responses, models.QRCodeResponse{
			ID:             qr.ID,
			URL:            qr.URL,
			QRCodeURL:      fmt.Sprintf("/api/qrcodes/%s/image", qr.ID),
			Platform:       qr.Platform,
			CreatorID:      qr.CreatorID,
			CreatorUsername: qr.CreatorUsername,
			CreatedAt:      qr.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return responses, total, nil
}

func GetQRCodeByID(id string) (*models.QRCode, error) {
	var qrcode models.QRCode
	if err := models.DB.Where("id = ?", id).First(&qrcode).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("QR code not found")
		}
		return nil, err
	}
	return &qrcode, nil
}

func DeleteQRCode(id string) error {
	// 先获取二维码记录
	qrcode, err := GetQRCodeByID(id)
	if err != nil {
		return err
	}

	// 删除文件
	if qrcode.QRCodePath != "" {
		if err := os.Remove(qrcode.QRCodePath); err != nil {
			// 如果文件不存在或删除失败，记录错误但不阻止数据库删除
			fmt.Printf("Warning: Failed to delete QR code file: %v\n", err)
		}
	}

	// 删除数据库记录
	if err := models.DB.Where("id = ?", id).Delete(&models.QRCode{}).Error; err != nil {
		return fmt.Errorf("failed to delete QR code from database: %w", err)
	}

	return nil
}

func DeleteQRCodes(ids []string) (int, error) {
	if len(ids) == 0 {
		return 0, fmt.Errorf("no IDs provided")
	}

	// 获取所有要删除的二维码记录
	var qrcodes []models.QRCode
	if err := models.DB.Where("id IN ?", ids).Find(&qrcodes).Error; err != nil {
		return 0, fmt.Errorf("failed to find QR codes: %w", err)
	}

	deletedCount := 0
	// 删除文件
	for _, qr := range qrcodes {
		if qr.QRCodePath != "" {
			if err := os.Remove(qr.QRCodePath); err != nil {
				fmt.Printf("Warning: Failed to delete QR code file: %v\n", err)
			}
		}
		deletedCount++
	}

	// 批量删除数据库记录
	if err := models.DB.Where("id IN ?", ids).Delete(&models.QRCode{}).Error; err != nil {
		return 0, fmt.Errorf("failed to delete QR codes from database: %w", err)
	}

	return deletedCount, nil
}

