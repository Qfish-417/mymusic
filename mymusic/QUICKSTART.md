# 快速开始指南

## 一、环境准备

### 1. 安装 Go
确保已安装 Go 1.23 或更高版本：
```bash
go version
```

### 2. 安装 MySQL
确保 MySQL 5.7+ 已安装并运行：
```bash
mysql --version
```

### 3. 安装 Redis
确保 Redis 6.0+ 已安装并运行：
```bash
redis-cli ping
```

## 二、数据库设置

### 1. 创建数据库
```sql
CREATE DATABASE ding CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE ding;
```

### 2. 创建用户表（如果还没有）
```sql
CREATE TABLE `admin` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT 'AdminID',
    `user` VARCHAR(50) NOT NULL UNIQUE COMMENT 'Admin',
    `password` VARCHAR(255) NOT NULL COMMENT 'Password',
    `role` VARCHAR(20) NOT NULL DEFAULT 'admin' COMMENT 'role',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT 'time',
    PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='admin_table';
```

### 3. 创建音乐相关表
执行 `internal/model/music.sql` 文件中的所有 SQL 语句。

## 三、配置修改

### 1. 修改数据库连接
编辑 `etc/user-api.yaml` 和 `etc/mymusic-api.yaml`，修改数据库连接字符串：
```yaml
mysqlConfig:
  datasource: "root:你的密码@tcp(127.0.0.1:3306)/ding?charset=utf8mb4&parseTime=true&loc=Local"
```

### 2. 修改 Redis 配置（如果需要）
```yaml
RedisConfig:
  Host: "127.0.0.1:6379"
```

## 四、运行项目

### 1. 安装依赖
```bash
cd mymusic
go mod download
```

### 2. 启动用户服务
```bash
go run user.go
```
服务将在 `http://localhost:8888` 启动

### 3. 启动音乐服务（新终端）
```bash
go run mymusic.go
```
服务将在 `http://localhost:8888` 启动（如果端口冲突，修改配置文件中的端口）

## 五、访问前端

### 方式1：直接打开
直接用浏览器打开 `frontend/index.html` 文件

### 方式2：使用 HTTP 服务器
```bash
cd frontend
# Python 3
python -m http.server 8080

# 或使用 Node.js
npx http-server -p 8080
```
然后访问 `http://localhost:8080`

### 方式3：配置 CORS（如果前后端分离部署）
在后端代码中添加 CORS 中间件，允许前端域名访问。

## 六、测试功能

### 1. 注册用户
- 点击"注册"按钮
- 输入用户名和密码
- 点击"注册"

### 2. 登录
- 点击"登录"按钮
- 输入刚才注册的用户名和密码
- 点击"登录"

### 3. 查看音乐列表
- 登录后，首页会显示音乐列表
- 可以点击音乐项查看详情

### 4. 播放音乐
- 点击音乐列表中的任意音乐
- 播放器会显示，可以播放音乐
- 可以看到进度条、歌词、评论

### 5. 点赞和收藏
- 在播放页面点击"点赞"或"收藏"按钮
- 需要先登录

### 6. 发表评论
- 在播放页面的评论区域输入评论
- 点击"发表评论"
- 需要先登录

### 7. 查看我的收藏
- 点击右上角的"我的收藏"按钮
- 查看已收藏的音乐列表

## 七、常见问题

### 1. 数据库连接失败
- 检查 MySQL 服务是否运行
- 检查数据库连接字符串是否正确
- 检查数据库用户权限

### 2. Redis 连接失败
- 检查 Redis 服务是否运行
- 检查 Redis 配置是否正确

### 3. 前端无法访问后端
- 检查后端服务是否启动
- 检查 `frontend/js/api.js` 中的 `API_BASE_URL` 是否正确
- 检查浏览器控制台是否有 CORS 错误

### 4. 音频无法播放
- 检查音频文件路径是否正确
- 检查音频文件是否存在
- 检查浏览器是否支持该音频格式

### 5. 文件上传功能
当前版本的文件上传功能为简化实现，实际文件上传需要：
- 使用 `multipart/form-data` 处理文件上传
- 保存文件到服务器指定目录
- 更新数据库中的文件路径

## 八、下一步开发

1. **完善文件上传功能**
   - 实现真实的文件上传
   - 添加文件类型验证
   - 添加文件大小限制

2. **音频处理**
   - 集成音频处理库解析音频时长
   - 自动提取音频元数据
   - 生成音频封面

3. **功能增强**
   - 添加音乐搜索功能
   - 添加音乐分类
   - 添加播放列表
   - 添加播放历史

4. **性能优化**
   - 添加缓存机制
   - 优化数据库查询
   - 前端虚拟滚动

5. **安全增强**
   - 密码加密存储
   - 添加输入验证
   - 防止 SQL 注入和 XSS 攻击
