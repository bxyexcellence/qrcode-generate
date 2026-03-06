-- 创建数据库
CREATE DATABASE IF NOT EXISTS qrcode_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 使用数据库
USE qrcode_db;

-- 注意：表结构将由GORM自动创建，此文件仅用于创建数据库
-- 如果需要手动创建表，可以使用以下SQL：

-- CREATE TABLE IF NOT EXISTS qrcodes (
--     id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
--     url VARCHAR(500) NOT NULL,
--     qrcode_path VARCHAR(255),
--     created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
--     INDEX idx_created_at (created_at)
-- ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

