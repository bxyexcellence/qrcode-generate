package config

import (
	"fmt"
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	ServerPort string
	QRCodeDir  string
	Env        string // 环境: development 或 production
}

// ConfigFile 配置文件结构
type ConfigFile struct {
	Database struct {
		Host     string `yaml:"host"`
		Port     string `yaml:"port"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		Name     string `yaml:"name"`
	} `yaml:"database"`
	Server struct {
		Port     string `yaml:"port"`
		QRCodeDir string `yaml:"qrcode_dir"`
	} `yaml:"server"`
	Env string `yaml:"env"`
}

func LoadConfig() *Config {
	cfg := &Config{}

	// 1. 首先从配置文件加载（如果存在）
	loadFromFile(cfg)

	// 2. 环境变量覆盖配置文件（优先级更高）
	// 环境变量
	if env := getEnv("ENV", ""); env != "" {
		cfg.Env = env
	} else if cfg.Env == "" {
		cfg.Env = "development"
	}

	// 数据库配置
	if dbHost := getEnv("DB_HOST", ""); dbHost != "" {
		cfg.DBHost = dbHost
	} else if cfg.DBHost == "" {
		cfg.DBHost = "127.0.0.1"
	}

	if dbPort := getEnv("DB_PORT", ""); dbPort != "" {
		cfg.DBPort = dbPort
	} else if cfg.DBPort == "" {
		cfg.DBPort = "3306"
	}

	if dbUser := getEnv("DB_USER", ""); dbUser != "" {
		cfg.DBUser = dbUser
	} else if cfg.DBUser == "" {
		cfg.DBUser = "root"
	}

	if dbPassword := getEnv("DB_PASSWORD", ""); dbPassword != "" {
		cfg.DBPassword = dbPassword
	}

	if dbName := getEnv("DB_NAME", ""); dbName != "" {
		cfg.DBName = dbName
	} else if cfg.DBName == "" {
		cfg.DBName = "qrcode_db"
	}

	// 服务器配置
	if serverPort := getEnv("SERVER_PORT", ""); serverPort != "" {
		cfg.ServerPort = serverPort
	} else if cfg.ServerPort == "" {
		cfg.ServerPort = "8080"
	}

	if qrcodeDir := getEnv("QRCODE_DIR", ""); qrcodeDir != "" {
		cfg.QRCodeDir = qrcodeDir
	} else if cfg.QRCodeDir == "" {
		cfg.QRCodeDir = "./qrcodes"
	}

	return cfg
}

// loadFromFile 从配置文件加载配置
func loadFromFile(cfg *Config) {
	// 查找配置文件，按优先级：当前目录 -> backend目录 -> 项目根目录
	configPaths := []string{
		"config.yaml",
		"backend/config.yaml",
		"./config.yaml",
	}

	var configPath string
	for _, path := range configPaths {
		if _, err := os.Stat(path); err == nil {
			configPath = path
			break
		}
	}

	// 如果找不到配置文件，使用默认值
	if configPath == "" {
		return
	}

	// 读取配置文件
	data, err := os.ReadFile(configPath)
	if err != nil {
		log.Printf("Warning: Failed to read config file %s: %v", configPath, err)
		return
	}

	var configFile ConfigFile
	if err := yaml.Unmarshal(data, &configFile); err != nil {
		log.Printf("Warning: Failed to parse config file %s: %v", configPath, err)
		return
	}

	// 从配置文件填充配置
	if configFile.Database.Host != "" {
		cfg.DBHost = configFile.Database.Host
	}
	if configFile.Database.Port != "" {
		cfg.DBPort = configFile.Database.Port
	}
	if configFile.Database.User != "" {
		cfg.DBUser = configFile.Database.User
	}
	if configFile.Database.Password != "" {
		cfg.DBPassword = configFile.Database.Password
	}
	if configFile.Database.Name != "" {
		cfg.DBName = configFile.Database.Name
	}
	if configFile.Server.Port != "" {
		cfg.ServerPort = configFile.Server.Port
	}
	if configFile.Server.QRCodeDir != "" {
		cfg.QRCodeDir = configFile.Server.QRCodeDir
	}
	if configFile.Env != "" {
		cfg.Env = configFile.Env
	}

	log.Printf("Configuration loaded from %s", configPath)
}

func (c *Config) GetDSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

