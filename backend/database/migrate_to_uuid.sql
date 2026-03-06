-- 迁移脚本：将qrcodes表的id从自增整数改为UUID字符串
-- 注意：此脚本会删除现有数据，请先备份！

USE qrcode_db;

-- 方案1：如果表中有数据需要保留，先备份
-- CREATE TABLE qrcodes_backup AS SELECT * FROM qrcodes;

-- 方案2：删除旧表并重新创建（会丢失所有数据）
DROP TABLE IF EXISTS qrcodes;

-- 表结构将由GORM的AutoMigrate自动创建
-- 或者手动创建：
CREATE TABLE IF NOT EXISTS qrcodes (
    id VARCHAR(36) PRIMARY KEY,
    url VARCHAR(500) NOT NULL,
    qrcode_path VARCHAR(255),
    platform VARCHAR(50) DEFAULT 'taobao',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_platform (platform),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

