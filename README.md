# 批量 URL 转二维码生成工具

基于 React + Ant Design 前端与 Go 后端的批量 URL 转二维码生成系统，支持 Excel 批量导入、MySQL 持久化与生产环境一键部署。

## 功能特性

- 上传 Excel（.xlsx / .xls），自动解析第一列 URL 列表
- 批量生成二维码，支持查看、管理、下载
- MySQL 持久化，主键为 UUID
- 用户与权限（管理员可管理用户）

## 技术栈

| 前端 | 后端 |
|------|------|
| React 18, Ant Design 5 | Go 1.21+, Gin, GORM |
| Axios, qrcode.react, xlsx | MySQL, excelize, go-qrcode |

## 环境要求

- Go 1.21+
- Node.js 16+、npm 或 pnpm
- MySQL 5.7+ 或 8.0+

## 项目结构

```
qrcode-generate/
├── frontend/           # React 前端
├── backend/            # Go 后端（config、models、handlers、services）
├── build.sh            # 本地构建（前端 build + 复制到 backend/static + 编译后端）
├── build-linux.sh      # 生成 Linux 部署包 dist/qrcode-generate-linux.tar.gz
└── README.md
```

## 本地开发

### 1. 创建数据库

```bash
mysql -u root -p -e "CREATE DATABASE qrcode_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
```

### 2. 后端

```bash
cd backend
go mod download
# 可选：环境变量 或 修改 config/config.go / config.yaml
export DB_HOST=localhost DB_PORT=3306 DB_USER=root DB_PASSWORD=你的密码 DB_NAME=qrcode_db SERVER_PORT=8080 QRCODE_DIR=./qrcodes
go run main.go
```

后端默认：`http://localhost:8080`。

### 3. 前端（新终端）

```bash
cd frontend
npm install   # 或 pnpm install
npm start
```

前端默认：`http://localhost:3000`。API 基址可在 `frontend/src/services/api.js` 或 `.env` 中配置。

### 4. 验证

- 后端：访问 `http://localhost:8080/api/qrcodes` 应返回 JSON。
- 前端：打开 `http://localhost:3000`，可上传 Excel 并生成二维码。

## 生产构建与运行

```bash
./build.sh
cd backend
cp config.yaml.example config.yaml   # 编辑数据库与端口
# 配置中设置 env: production
ENV=production ./qrcode-generate     # 或 go run main.go
```

访问 `http://localhost:8080`（前后端同域，静态来自 `backend/static/`）。

## Linux 部署包（宝塔等）

```bash
./build-linux.sh
```

生成 `dist/qrcode-generate-linux.tar.gz`。上传到服务器解压后：

1. 在宝塔创建 MySQL 数据库（utf8mb4），记下用户名、密码、库名。
2. `cp config.yaml.example config.yaml`，修改 `database` 与 `server.port`，**必须设置 `env: production`**。
3. 权限：`chmod +x qrcode-generate start.sh stop.sh`，`chmod -R 777 qrcodes uploads`。
4. 启动：`./start.sh` 或配置 systemd（见下）。
5. 可选：宝塔 Nginx 反向代理到 `http://127.0.0.1:8080`，并配置 SSL。

### systemd 示例

```ini
[Unit]
Description=QRCode Generate Service
After=network.target mysql.service

[Service]
Type=simple
User=www
Group=www
WorkingDirectory=/www/wwwroot/qrcode-generate-linux
ExecStart=/www/wwwroot/qrcode-generate-linux/qrcode-generate
Environment="ENV=production"
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

### 部署注意

- 生产必须在 `config.yaml` 中设置 `env: production`。
- 确保 `static/` 存在且含前端构建文件（由 `build.sh` / `build-linux.sh` 产出）。
- 数据库密码建议用环境变量，不要写死在配置中。
- 建议使用 Nginx 反向代理 + HTTPS，并用 systemd 做进程守护。

## 数据库迁移（自增 ID → UUID）

若表已存在且 `id` 为自增整型，改为 UUID 时需迁移：

- **开发/可丢数据**：`DROP TABLE qrcodes;` 后重启服务，由 GORM 按新模型建表。
- **保留数据**：备份表，删表后按新结构建表（id 为 `VARCHAR(36)`），再编写脚本将旧数据映射为新 UUID 并插入。生产环境请先备份再操作。

## API 摘要

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/upload` | 上传 Excel，返回生成的二维码列表 |
| GET  | `/api/qrcodes` | 获取二维码列表 |
| GET  | `/api/qrcodes/:id/image` | 获取二维码 PNG 图片 |

## Excel 格式

第一列为 URL，首行可为表头（如「URL」「url」「链接」），会自动跳过。支持 .xlsx、.xls。

## 常见问题

- **数据库连接失败**：检查 MySQL 是否运行、账号密码与库名、`config.yaml` / 环境变量。
- **前端连不上后端**：确认后端已启动、端口正确，并检查 CORS 与前端 API 基址。
- **二维码/静态页 404**：确认已执行构建且 `backend/static/`（或部署包内 `static/`）存在且权限正确。
- **Go 依赖慢**：`go env -w GOPROXY=https://goproxy.cn,direct`
- **npm 慢**：`npm config set registry https://registry.npmmirror.com`

## 许可证

MIT
