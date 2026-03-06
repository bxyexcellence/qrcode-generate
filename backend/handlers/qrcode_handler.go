package handlers

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"qrcode-generate/models"
	"qrcode-generate/services"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

func UploadExcel(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	// 保存上传的文件
	uploadPath := "./uploads"
	if err := os.MkdirAll(uploadPath, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create upload directory"})
		return
	}

	filePath := filepath.Join(uploadPath, file.Filename)
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	// 获取平台参数，默认为taobao
	platform := c.DefaultPostForm("platform", "taobao")

	// 获取当前用户信息
	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")
	creatorID := ""
	creatorUsername := ""
	if userID != nil {
		creatorID = userID.(string)
	}
	if username != nil {
		creatorUsername = username.(string)
	}

	// 处理Excel文件
	qrcodes, err := services.ProcessExcelFile(filePath, platform, creatorID, creatorUsername)
	if err != nil {
		os.Remove(filePath) // 清理上传的文件
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 清理上传的Excel文件
	os.Remove(filePath)

	// 转换为响应格式
	var responses []map[string]interface{}
	for _, qr := range qrcodes {
		responses = append(responses, map[string]interface{}{
			"id":              qr.ID,
			"url":             qr.URL,
			"qrcode_url":      "/api/qrcodes/" + qr.ID + "/image",
			"creator_id":      qr.CreatorID,
			"creator_username": qr.CreatorUsername,
			"created_at":      qr.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "QR codes generated successfully",
		"data":    responses,
		"count":   len(responses),
	})
}

func GetQRCodeList(c *gin.Context) {
	// 获取分页参数
	page := 1
	pageSize := 10
	platform := c.DefaultQuery("platform", "taobao") // 默认平台为taobao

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

	qrcodes, total, err := services.GetAllQRCodes(page, pageSize, platform)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      qrcodes,
		"total":     total,
		"page":      page,
		"pageSize":  pageSize,
		"totalPages": (int(total) + pageSize - 1) / pageSize,
	})
}

func CreateQRCode(c *gin.Context) {
	var req struct {
		URL      string `json:"url" binding:"required"`
		Platform string `json:"platform"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "URL is required"})
		return
	}

	// 验证和规范化URL
	urlStr := strings.TrimSpace(req.URL)
	if urlStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "URL cannot be empty"})
		return
	}

	// 如果URL不包含协议，添加https://
	if !strings.HasPrefix(urlStr, "http://") && !strings.HasPrefix(urlStr, "https://") {
		urlStr = "https://" + urlStr
	}

	// 验证URL格式
	_, err := url.Parse(urlStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL format"})
		return
	}

	// 获取平台参数，默认为taobao
	platform := req.Platform
	if platform == "" {
		platform = "taobao"
	}

	// 获取当前用户信息
	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")
	creatorID := ""
	creatorUsername := ""
	if userID != nil {
		creatorID = userID.(string)
	}
	if username != nil {
		creatorUsername = username.(string)
	}

	// 生成二维码
	qrcode, err := services.GenerateQRCodeForURL(urlStr, platform, creatorID, creatorUsername)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "QR code generated successfully",
		"data": map[string]interface{}{
			"id":              qrcode.ID,
			"url":             qrcode.URL,
			"qrcode_url":      "/api/qrcodes/" + qrcode.ID + "/image",
			"creator_id":      qrcode.CreatorID,
			"creator_username": qrcode.CreatorUsername,
			"created_at":      qrcode.CreatedAt.Format("2006-01-02 15:04:05"),
		},
	})
}

func GetQRCodeImage(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	qrcode, err := services.GetQRCodeByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// 检查文件是否存在
	if _, err := os.Stat(qrcode.QRCodePath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "QR code image not found"})
		return
	}

	// 设置响应头
	c.Header("Content-Type", "image/png")
	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=qrcode-%s.png", id))
	// CORS 头由全局中间件处理，这里不需要单独设置
	
	c.File(qrcode.QRCodePath)
}

func DeleteQRCode(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := services.DeleteQRCode(id); err != nil {
		if err.Error() == "QR code not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "QR code deleted successfully",
	})
}

func BatchDeleteQRCodes(c *gin.Context) {
	var req struct {
		IDs []string `json:"ids" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "IDs are required"})
		return
	}

	if len(req.IDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "IDs cannot be empty"})
		return
	}

	deletedCount, err := services.DeleteQRCodes(req.IDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "QR codes deleted successfully",
		"deleted_count": deletedCount,
	})
}

func ExportQRCodes(c *gin.Context) {
	// 获取所有二维码的完整信息（包括文件路径）
	var qrcodes []models.QRCode
	if err := models.DB.Order("created_at DESC").Find(&qrcodes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 创建Excel文件
	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Printf("Error closing file: %v\n", err)
		}
	}()

	sheetName := "二维码列表"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create sheet"})
		return
	}

	// 设置表头
	headers := []string{"ID", "URL", "二维码", "创建人", "创建时间"}
	for i, header := range headers {
		cell := fmt.Sprintf("%c1", 'A'+i)
		f.SetCellValue(sheetName, cell, header)
	}

	// 设置列宽（Excel列宽单位：字符数）
	f.SetColWidth(sheetName, "A", "A", 10)  // ID列
	f.SetColWidth(sheetName, "B", "B", 40)  // URL列
	f.SetColWidth(sheetName, "C", "C", 18)  // 二维码列（18字符≈126像素，足够容纳79像素图片）
	f.SetColWidth(sheetName, "D", "D", 15)  // 创建人列
	f.SetColWidth(sheetName, "E", "E", 20)  // 创建时间列
	
	// 设置表头行高
	f.SetRowHeight(sheetName, 1, 25)

	// 填充数据并插入图片
	for i, qr := range qrcodes {
		row := i + 2
		// 写入ID
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), qr.ID)
		// 写入URL
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), qr.URL)
		// 写入创建人
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), qr.CreatorUsername)
		// 写入创建时间
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), qr.CreatedAt.Format("2006-01-02 15:04:05"))

		// 插入二维码图片
		if qr.QRCodePath != "" {
			// 检查文件是否存在
			if fileInfo, err := os.Stat(qr.QRCodePath); err == nil && !fileInfo.IsDir() {
				// 使用绝对路径确保能找到文件
				absPath, err := filepath.Abs(qr.QRCodePath)
				if err != nil {
					absPath = qr.QRCodePath
				}
				
				// 插入图片到Excel单元格
				// 二维码图片512x512，需要适当缩放以适应单元格
				// 单元格宽度18字符≈126像素，高度100像素
				// 图片缩放到约80x80像素，居中显示
				if err := f.AddPicture(sheetName, fmt.Sprintf("C%d", row), absPath, &excelize.GraphicOptions{
					ScaleX: 0.16,  // 缩放比例16%，512*0.16≈82像素
					ScaleY: 0.16,
					OffsetX: 5,    // 水平偏移5像素，使图片居中
					OffsetY: 5,    // 垂直偏移5像素，使图片居中
				}); err != nil {
					fmt.Printf("Warning: Failed to add picture for QR code %d (path: %s): %v\n", qr.ID, absPath, err)
				} else {
					// 设置行高以适应图片（79像素图片 + 22像素边距 = 101像素，设为100）
					if err := f.SetRowHeight(sheetName, row, 100); err != nil {
						fmt.Printf("Warning: Failed to set row height for row %d: %v\n", row, err)
					}
					// 设置单元格垂直对齐为居中
					style, _ := f.NewStyle(&excelize.Style{
						Alignment: &excelize.Alignment{
							Vertical: "center",
							Horizontal: "center",
						},
					})
					f.SetCellStyle(sheetName, fmt.Sprintf("C%d", row), fmt.Sprintf("C%d", row), style)
				}
			}
		}
	}

	// 删除默认Sheet
	f.DeleteSheet("Sheet1")
	f.SetActiveSheet(index)

	// 设置响应头
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=qrcodes.xlsx")

	// 写入响应
	if err := f.Write(c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to write file"})
		return
	}
}

