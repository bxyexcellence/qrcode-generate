#!/bin/bash

# 二维码生成系统 - Linux 构建脚本（用于宝塔面板部署）
# 此脚本将构建 Linux 版本并打包部署文件

set -e  # 遇到错误立即退出

echo "=========================================="
echo "开始构建 Linux 部署包（宝塔面板）"
echo "=========================================="

# 获取脚本所在目录
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# 部署包目录
PACKAGE_NAME="qrcode-generate-linux"
PACKAGE_DIR="dist/$PACKAGE_NAME"
rm -rf "dist"
mkdir -p "$PACKAGE_DIR"

# 获取绝对路径（在进入 backend 目录之前）
ABS_PACKAGE_DIR="$(cd "$PACKAGE_DIR" && pwd)"
echo "部署包目录: $ABS_PACKAGE_DIR"

# 1. 构建前端
echo ""
echo "步骤 1/4: 构建前端应用..."
cd frontend

# 检查 node_modules 是否存在
if [ ! -d "node_modules" ]; then
    echo "检测到 node_modules 不存在，正在安装依赖..."
    if command -v pnpm &> /dev/null; then
        pnpm install
    elif command -v npm &> /dev/null; then
        npm install
    else
        echo "错误: 未找到 pnpm 或 npm，请先安装 Node.js"
        exit 1
    fi
fi

# 执行构建（使用生产环境配置）
echo "使用生产环境配置构建前端..."
if command -v pnpm &> /dev/null; then
    pnpm run build
else
    npm run build
fi

if [ ! -d "build" ]; then
    echo "错误: 前端构建失败，build 目录不存在"
    exit 1
fi

echo "✓ 前端构建完成"
cd ..

# 2. 复制前端构建产物
echo ""
echo "步骤 2/4: 复制前端构建产物..."

mkdir -p "$PACKAGE_DIR/static"
cp -r frontend/build/* "$PACKAGE_DIR/static/"

echo "✓ 前端构建产物已复制"

# 3. 交叉编译 Linux 后端
echo ""
echo "步骤 3/4: 交叉编译 Linux 后端程序..."

cd backend

# 检查 Go 是否安装
if ! command -v go &> /dev/null; then
    echo "❌ 错误: 未找到 Go 编译器，请先安装 Go 1.21+"
    exit 1
fi

# 设置交叉编译环境变量
export GOOS=linux
export GOARCH=amd64
export CGO_ENABLED=0

# 编译 Linux 版本
echo "正在编译 Linux amd64 版本..."
echo "输出路径: $ABS_PACKAGE_DIR/qrcode-generate"
echo "当前工作目录: $(pwd)"

ENV=production go build -ldflags="-s -w" -o "$ABS_PACKAGE_DIR/qrcode-generate" .

if [ -f "$ABS_PACKAGE_DIR/qrcode-generate" ]; then
    # 添加执行权限
    chmod +x "$ABS_PACKAGE_DIR/qrcode-generate"
    echo "✓ Linux 后端编译完成: $ABS_PACKAGE_DIR/qrcode-generate"
    # 验证文件类型
    file "$ABS_PACKAGE_DIR/qrcode-generate" || true
else
    echo "❌ 后端编译失败：文件不存在"
    echo "检查路径: $ABS_PACKAGE_DIR"
    exit 1
fi

cd ..

# 4. 复制配置文件和必要文件
echo ""
echo "步骤 4/4: 打包部署文件..."

# 复制配置文件示例
cp backend/config.yaml.example "$PACKAGE_DIR/config.yaml.example"

# 复制数据库初始化脚本
mkdir -p "$PACKAGE_DIR/database"
cp backend/database/*.sql "$PACKAGE_DIR/database/" 2>/dev/null || true

# 创建启动脚本
cat > "$PACKAGE_DIR/start.sh" << 'EOF'
#!/bin/bash

# 二维码生成系统启动脚本

# 获取脚本所在目录
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# 检查配置文件
if [ ! -f "config.yaml" ]; then
    echo "提示: 未找到 config.yaml 配置文件"
    echo "请复制 config.yaml.example 为 config.yaml 并修改配置"
    echo ""
    echo "快速创建配置文件:"
    echo "  cp config.yaml.example config.yaml"
    echo "  nano config.yaml  # 或使用其他编辑器"
    exit 1
fi

# 检查可执行文件是否存在
if [ ! -f "qrcode-generate" ]; then
    echo "❌ 错误: 未找到 qrcode-generate 可执行文件"
    echo ""
    echo "可能的原因："
    echo "1. 文件未正确上传到服务器"
    echo "2. 文件权限问题"
    echo ""
    echo "解决方法："
    echo "1. 检查文件是否存在: ls -la qrcode-generate"
    echo "2. 检查文件权限: chmod +x qrcode-generate"
    echo "3. 如果文件不存在，请重新构建并上传部署包"
    exit 1
fi

# 检查文件是否有执行权限
if [ ! -x "qrcode-generate" ]; then
    echo "提示: 添加执行权限..."
    chmod +x qrcode-generate
fi

# 创建必要的目录
mkdir -p qrcodes
mkdir -p uploads
mkdir -p logs

# 设置生产环境并启动
export ENV=production
echo "正在启动服务..."
echo "配置文件: config.yaml"
echo "环境: production"
echo "工作目录: $(pwd)"
echo "可执行文件: $(pwd)/qrcode-generate"
echo ""

./qrcode-generate
EOF

chmod +x "$PACKAGE_DIR/start.sh"

# 创建停止脚本
cat > "$PACKAGE_DIR/stop.sh" << 'EOF'
#!/bin/bash

# 停止二维码生成系统

PID=$(ps aux | grep '[q]rcode-generate' | awk '{print $2}')

if [ -z "$PID" ]; then
    echo "服务未运行"
    exit 0
fi

echo "正在停止服务 (PID: $PID)..."
kill $PID

# 等待进程结束
sleep 2

# 如果还在运行，强制杀死
if ps -p $PID > /dev/null 2>&1; then
    echo "强制停止服务..."
    kill -9 $PID
fi

echo "服务已停止"
EOF

chmod +x "$PACKAGE_DIR/stop.sh"

# 创建 README
cat > "$PACKAGE_DIR/README.md" << 'EOF'
# 二维码生成系统 - 部署说明

## 文件说明

- `qrcode-generate` - 主程序（Linux 可执行文件）
- `static/` - 前端静态文件目录
- `config.yaml.example` - 配置文件示例
- `start.sh` - 启动脚本
- `stop.sh` - 停止脚本
- `database/` - 数据库初始化脚本

## 快速开始

### 1. 配置数据库

```bash
# 复制配置文件
cp config.yaml.example config.yaml

# 编辑配置文件
nano config.yaml  # 或使用其他编辑器
```

修改 `config.yaml` 中的数据库配置：
- `database.host` - 数据库主机
- `database.port` - 数据库端口
- `database.user` - 数据库用户名
- `database.password` - 数据库密码
- `database.name` - 数据库名称
- `server.port` - 服务端口

### 2. 初始化数据库

```bash
# 登录 MySQL
mysql -u root -p

# 创建数据库
CREATE DATABASE IF NOT EXISTS qrcode_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

# 退出 MySQL，然后执行初始化脚本（如果需要）
mysql -u root -p qrcode_db < database/init.sql
```

### 3. 启动服务

```bash
# 方式一：使用启动脚本（推荐）
./start.sh

# 方式二：直接运行
export ENV=production
./qrcode-generate
```

### 4. 停止服务

```bash
./stop.sh
```

## 宝塔面板部署

### 方式一：使用宝塔的 Node.js 项目管理（不推荐，因为这是 Go 应用）

### 方式二：使用系统服务（推荐）

1. 上传部署包到服务器（如 `/www/wwwroot/qrcode-generate/`）

2. 配置数据库和端口（编辑 `config.yaml`）

3. 创建 systemd 服务文件：

```bash
sudo nano /etc/systemd/system/qrcode-generate.service
```

内容：
```ini
[Unit]
Description=QRCode Generate Service
After=network.target mysql.service

[Service]
Type=simple
User=www
WorkingDirectory=/www/wwwroot/qrcode-generate
ExecStart=/www/wwwroot/qrcode-generate/qrcode-generate
Environment="ENV=production"
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

4. 启动服务：

```bash
sudo systemctl daemon-reload
sudo systemctl enable qrcode-generate
sudo systemctl start qrcode-generate
sudo systemctl status qrcode-generate
```

5. 在宝塔面板中配置反向代理（如果需要域名访问）

## 环境变量

可以通过环境变量覆盖配置文件设置：

```bash
export DB_HOST=127.0.0.1
export DB_PORT=3306
export DB_USER=root
export DB_PASSWORD=your_password
export DB_NAME=qrcode_db
export SERVER_PORT=8080
export ENV=production
```

## 日志

服务日志会输出到标准输出，可以通过重定向保存：

```bash
./qrcode-generate >> logs/app.log 2>&1
```

## 故障排查

1. **端口被占用**：修改 `config.yaml` 中的 `server.port`
2. **数据库连接失败**：检查数据库配置和 MySQL 服务状态
3. **权限问题**：确保 `qrcode-generate` 有执行权限：`chmod +x qrcode-generate`
4. **静态文件404**：确保 `static/` 目录存在且包含前端构建文件
EOF

# 创建压缩包
echo ""
echo "正在创建压缩包..."
cd dist
tar -czf "${PACKAGE_NAME}.tar.gz" "$PACKAGE_NAME"
cd ..

echo ""
echo "=========================================="
echo "构建完成！"
echo "=========================================="
echo ""
echo "部署包位置: dist/${PACKAGE_NAME}.tar.gz"
echo ""
echo "部署步骤："
echo "1. 将压缩包上传到宝塔服务器"
echo "2. 解压: tar -xzf ${PACKAGE_NAME}.tar.gz"
echo "3. 进入目录: cd ${PACKAGE_NAME}"
echo "4. 复制配置文件: cp config.yaml.example config.yaml"
echo "5. 编辑配置: nano config.yaml"
echo "6. 启动服务: ./start.sh"
echo ""
echo "详细说明请查看: dist/${PACKAGE_NAME}/README.md"
echo ""

