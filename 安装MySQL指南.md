# MySQL安装指南（macOS）

## 检查结果

**系统当前未安装MySQL**

## 安装方法

### 方法1：使用Homebrew（推荐）

#### 步骤1：检查Homebrew

```bash
which brew
```

如果没有安装Homebrew，先安装：

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
```

#### 步骤2：安装MySQL

```bash
brew install mysql
```

#### 步骤3：启动MySQL服务

```bash
brew services start mysql
```

#### 步骤4：设置root密码（首次安装后）

```bash
mysql_secure_installation
```

按照提示设置root密码。

#### 步骤5：验证安装

```bash
mysql -u root -p
```

输入密码后，如果成功进入MySQL命令行，说明安装成功。

---

### 方法2：使用MySQL官方安装包

1. 访问MySQL官网：https://dev.mysql.com/downloads/mysql/
2. 选择macOS版本下载
3. 运行安装程序
4. 按照向导完成安装
5. 在系统偏好设置中启动MySQL服务

---

## 安装后操作

### 1. 创建项目数据库

```bash
mysql -u root -p
```

在MySQL命令行中执行：

```sql
CREATE DATABASE qrcode_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
SHOW DATABASES;
exit;
```

### 2. 配置后端

设置环境变量：

```bash
export DB_PASSWORD=你设置的MySQL密码
```

或者修改 `backend/config/config.go` 中的默认密码。

### 3. 测试连接

```bash
mysql -u root -p -h 127.0.0.1 qrcode_db
```

---

## 快速安装命令（Homebrew方式）

```bash
# 安装MySQL
brew install mysql

# 启动服务
brew services start mysql

# 设置密码（交互式）
mysql_secure_installation

# 创建数据库
mysql -u root -p -e "CREATE DATABASE qrcode_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
```

---

## 验证安装

安装完成后，运行以下命令验证：

```bash
# 检查MySQL版本
mysql --version

# 检查服务状态
brew services list | grep mysql

# 测试连接
mysql -u root -p
```

---

## 常见问题

### Q: 安装后无法连接

**A:** 检查服务是否启动：
```bash
brew services list | grep mysql
```

如果状态不是 `started`，运行：
```bash
brew services start mysql
```

### Q: 忘记root密码

**A:** 重置密码：
```bash
# 停止MySQL
brew services stop mysql

# 以安全模式启动
mysqld_safe --skip-grant-tables &

# 连接MySQL
mysql -u root

# 重置密码
ALTER USER 'root'@'localhost' IDENTIFIED BY '新密码';
FLUSH PRIVILEGES;
exit;

# 重启MySQL
brew services restart mysql
```

---

安装完成后，回到项目目录运行后端服务即可。

