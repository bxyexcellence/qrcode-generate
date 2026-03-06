package models

import (
	"log"
	"qrcode-generate/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() error {
	cfg := config.LoadConfig()
	dsn := cfg.GetDSN()
	
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}

	// 自动迁移
	// 注意：如果表已存在且id列类型不匹配，需要先手动执行迁移脚本
	// 或者删除表让GORM重新创建（会丢失数据）
	err = DB.AutoMigrate(&QRCode{}, &User{})
	if err != nil {
		log.Printf("Warning: AutoMigrate failed: %v", err)
		log.Println("If you see 'Data truncated for column id' error, please run the migration script:")
		log.Println("mysql -u root -p < backend/database/migrate_to_uuid.sql")
		// 尝试删除表并重新创建（仅开发环境）
		// DB.Migrator().DropTable(&QRCode{})
		// err = DB.AutoMigrate(&QRCode{})
		// if err != nil {
		// 	return err
		// }
		return err
	}

	log.Println("Database connected successfully")
	return nil
}

