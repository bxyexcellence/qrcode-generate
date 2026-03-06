package services

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"qrcode-generate/models"

	"github.com/extrame/xls"
	"github.com/xuri/excelize/v2"
)

func ParseExcel(filePath string) ([]string, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	
	// 根据文件扩展名选择不同的解析方式
	if ext == ".xls" {
		return parseXLS(filePath)
	} else if ext == ".xlsx" {
		return parseXLSX(filePath)
	} else {
		return nil, fmt.Errorf("不支持的文件格式: %s，仅支持 .xlsx 和 .xls 格式", ext)
	}
}

// parseXLSX 解析 .xlsx 文件
func parseXLSX(filePath string) ([]string, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open excel file: %w", err)
	}
	defer f.Close()

	var urls []string
	sheetName := f.GetSheetName(0)
	if sheetName == "" {
		return nil, fmt.Errorf("no sheet found in excel file")
	}

	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("failed to get rows: %w", err)
	}

	for i, row := range rows {
		if len(row) > 0 && row[0] != "" {
			url := strings.TrimSpace(row[0])
			// 跳过表头（假设第一行可能是表头）
			if i == 0 && (url == "URL" || url == "url" || url == "链接") {
				continue
			}
			if url != "" {
				urls = append(urls, url)
			}
		}
	}

	return urls, nil
}

// parseXLS 解析 .xls 文件
func parseXLS(filePath string) ([]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	xlFile, err := xls.OpenReader(file, "utf-8")
	if err != nil {
		return nil, fmt.Errorf("failed to parse xls file: %w", err)
	}

	if xlFile.NumSheets() == 0 {
		return nil, fmt.Errorf("no sheet found in excel file")
	}

	// 读取第一个工作表
	sheet := xlFile.GetSheet(0)
	if sheet == nil {
		return nil, fmt.Errorf("failed to get first sheet")
	}

	var urls []string
	maxRow := int(sheet.MaxRow)
	
	for i := 0; i <= maxRow; i++ {
		row := sheet.Row(i)
		if row == nil {
			continue
		}

		// 获取第一列的值
		if row.LastCol() > 0 {
			cell := row.Col(0)
			url := strings.TrimSpace(cell)
			
			// 跳过空行
			if url == "" {
				continue
			}
			
			// 跳过表头（假设第一行可能是表头）
			if i == 0 && (url == "URL" || url == "url" || url == "链接") {
				continue
			}
			
			urls = append(urls, url)
		}
	}

	return urls, nil
}

func ProcessExcelFile(filePath string, platform string, creatorID string, creatorUsername string) ([]models.QRCode, error) {
	urls, err := ParseExcel(filePath)
	if err != nil {
		return nil, err
	}

	var qrcodes []models.QRCode
	for _, url := range urls {
		// 调用qrcode_service中的函数
		qrcode, err := GenerateQRCodeForURL(url, platform, creatorID, creatorUsername)
		if err != nil {
			return nil, fmt.Errorf("failed to generate QR code for URL %s: %w", url, err)
		}
		qrcodes = append(qrcodes, qrcode)
	}

	return qrcodes, nil
}

