# 音乐播放器项目

这是一个基于 Go-Zero 框架开发的音乐播放器项目，支持音乐上传、下载、播放、歌词显示、点赞、收藏和评论功能。

## 项目结构

```
mymusic/
├── etc/                    # 配置文件
│   ├── mymusic-api.yaml    # API服务配置
│   └── user-api.yaml       # 用户服务配置
├── frontend/               # 前端页面（前后端分离）
│   ├── index.html         # 主页面
│   ├── css/               # 样式文件
│   │   └── style.css
│   └── js/                # JavaScript文件
│       ├── api.js         # API调用封装
│       └── app.js         # 应用逻辑
├── internal/              # 内部代码
│   ├── biz/               # 业务层（错误处理、JWT等）
│   ├── config/            # 配置结构
│   ├── db/                # 数据库连接
│   ├── handler/           # HTTP处理器
│   │   ├── acount/        # 账户相关handler
│   │   └── music/         # 音乐相关handler
│   ├── logic/             # 业务逻辑
│   │   ├── acount/        # 账户相关逻辑
│   │   └── music/         # 音乐相关逻辑
│   ├── model/             # 数据模型
│   ├── svc/               # 服务上下文
│   └── types/             # 类型定义
├── mymusic.go             # 主程序入口
├── user.go                # 用户服务入口
├── music.api              # 音乐API定义
├── user.api               # 用户API定义
└── README.md              # 项目文档
```

## 功能特性

### 用户功能
- ✅ 用户注册
- ✅ 用户登录（JWT认证）
- ✅ 查看个人信息

### 音乐功能
- ✅ 音乐列表（分页）
- ✅ 音乐详情查看
- ✅ 音乐播放（带进度条）
- ✅ 歌词显示
- ✅ 音乐上传
- ✅ 音乐下载
- ✅ 音乐点赞/取消点赞
- ✅ 音乐收藏/取消收藏
- ✅ 查看收藏数量
- ✅ 个人收藏列表

### 评论功能
- ✅ 查看音乐评论
- ✅ 发表评论（需登录）

## 数据库设计

### 表结构

#### 1. admin 表（用户表）
```sql
CREATE TABLE `admin` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `user` VARCHAR(50) NOT NULL UNIQUE,
    `password` VARCHAR(255) NOT NULL,
    `role` VARCHAR(20) NOT NULL DEFAULT 'admin',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`)
);
```

#### 2. music 表（音乐表）
```sql
CREATE TABLE `music` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `title` VARCHAR(200) NOT NULL,
    `artist` VARCHAR(100) NOT NULL,
    `album` VARCHAR(100) DEFAULT '',
    `file_path` VARCHAR(500) NOT NULL,
    `cover_path` VARCHAR(500) DEFAULT '',
    `lyrics` TEXT,
    `duration` INT DEFAULT 0,
    `play_count` INT DEFAULT 0,
    `like_count` INT DEFAULT 0,
    `favorite_count` INT DEFAULT 0,
    `upload_user_id` BIGINT UNSIGNED NOT NULL,
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`)
);
```

#### 3. music_like 表（点赞表）
```sql
CREATE TABLE `music_like` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `music_id` BIGINT UNSIGNED NOT NULL,
    `user_id` BIGINT UNSIGNED NOT NULL,
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_music_user` (`music_id`, `user_id`)
);
```

#### 4. music_favorite 表（收藏表）
```sql
CREATE TABLE `music_favorite` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `music_id` BIGINT UNSIGNED NOT NULL,
    `user_id` BIGINT UNSIGNED NOT NULL,
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_music_user` (`music_id`, `user_id`)
);
```

#### 5. comment 表（评论表）
```sql
CREATE TABLE `comment` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `music_id` BIGINT UNSIGNED NOT NULL,
    `user_id` BIGINT UNSIGNED NOT NULL,
    `content` TEXT NOT NULL,
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`)
);
```

## API 接口文档

### 用户相关接口

#### 1. 用户注册
- **URL**: `POST /v1/user/register`
- **请求体**:
```json
{
    "username": "testuser",
    "password": "123456"
}
```
- **响应**:
```json
{
    "code": 200,
    "msg": "success",
    "data": {}
}
```

#### 2. 用户登录
- **URL**: `POST /v1/user/login`
- **请求体**:
```json
{
    "username": "testuser",
    "password": "123456"
}
```
- **响应**:
```json
{
    "code": 200,
    "msg": "success",
    "data": {
        "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
    }
}
```

#### 3. 获取用户信息（需登录）
- **URL**: `GET /v1/user/info`
- **请求头**: `Authorization: Bearer {token}`
- **响应**:
```json
{
    "code": 200,
    "msg": "success",
    "data": {
        "id": 1,
        "username": "testuser"
    }
}
```

### 音乐相关接口

#### 1. 获取音乐列表
- **URL**: `GET /v1/music/list?page=1&page_size=20`
- **响应**:
```json
{
    "code": 200,
    "msg": "success",
    "data": {
        "list": [
            {
                "id": 1,
                "title": "歌曲名",
                "artist": "艺术家",
                "album": "专辑",
                "file_path": "uploads/music/song.mp3",
                "cover_path": "uploads/covers/cover.jpg",
                "lyrics": "歌词内容",
                "duration": 180,
                "play_count": 100,
                "like_count": 50,
                "favorite_count": 30,
                "is_liked": false,
                "is_favorited": false,
                "upload_user_id": 1,
                "created_at": "2026-01-28 10:00:00"
            }
        ],
        "total": 100,
        "page": 1,
        "page_size": 20
    }
}
```

#### 2. 获取音乐详情
- **URL**: `GET /v1/music/:id`
- **响应**:
```json
{
    "code": 200,
    "msg": "success",
    "data": {
        "music": {
            "id": 1,
            "title": "歌曲名",
            ...
        },
        "comments": [
            {
                "id": 1,
                "music_id": 1,
                "user_id": 1,
                "username": "testuser",
                "content": "很好听！",
                "created_at": "2026-01-28 10:00:00"
            }
        ]
    }
}
```

#### 3. 上传音乐（需登录）
- **URL**: `POST /v1/music/upload`
- **请求头**: `Authorization: Bearer {token}`
- **请求体**:
```json
{
    "title": "歌曲名",
    "artist": "艺术家",
    "album": "专辑",
    "lyrics": "歌词内容"
}
```

#### 4. 下载音乐
- **URL**: `GET /v1/music/:id/download`

#### 5. 点赞/取消点赞（需登录）
- **URL**: `POST /v1/music/like`
- **请求头**: `Authorization: Bearer {token}`
- **请求体**:
```json
{
    "music_id": 1
}
```

#### 6. 收藏/取消收藏（需登录）
- **URL**: `POST /v1/music/favorite`
- **请求头**: `Authorization: Bearer {token}`
- **请求体**:
```json
{
    "music_id": 1
}
```

#### 7. 添加评论（需登录）
- **URL**: `POST /v1/music/comment`
- **请求头**: `Authorization: Bearer {token}`
- **请求体**:
```json
{
    "music_id": 1,
    "content": "评论内容"
}
```

#### 8. 获取我的收藏（需登录）
- **URL**: `GET /v1/music/my/favorites?page=1&page_size=20`
- **请求头**: `Authorization: Bearer {token}`

## 环境要求

- Go 1.23+
- MySQL 5.7+
- Redis 6.0+
- 现代浏览器（支持 ES6+）

## 安装和运行

### 1. 安装依赖

```bash
go mod download
```

### 2. 配置数据库

修改 `etc/user-api.yaml` 和 `etc/mymusic-api.yaml` 中的数据库配置：

```yaml
mysqlConfig:
  datasource: "root:password@tcp(127.0.0.1:3306)/database_name?charset=utf8mb4&parseTime=true&loc=Local"
```

### 3. 创建数据库表

执行 `internal/model/music.sql` 中的 SQL 语句创建表结构。

### 4. 配置 Redis

确保 Redis 服务运行在配置的地址和端口。

### 5. 运行服务

```bash
# 运行用户服务
go run user.go

# 运行音乐服务（在另一个终端）
go run mymusic.go
```

### 6. 访问前端

打开浏览器访问 `frontend/index.html`，或者使用 HTTP 服务器：

```bash
cd frontend
python -m http.server 8080
```

然后访问 `http://localhost:8080`

## 前端配置

修改 `frontend/js/api.js` 中的 `API_BASE_URL` 为你的后端服务地址：

```javascript
const API_BASE_URL = 'http://localhost:8888/v1';
```

## 项目特点

1. **前后端分离**: 前端使用纯 HTML/CSS/JavaScript，通过 RESTful API 与后端通信
2. **JWT 认证**: 使用 JWT Token 进行用户认证
3. **分页支持**: 音乐列表和收藏列表支持分页
4. **实时更新**: 点赞、收藏、评论数量实时更新
5. **响应式设计**: 前端界面适配不同屏幕尺寸

## 代码说明

### 后端架构

- **handler**: HTTP 请求处理器，负责参数解析和响应返回
- **logic**: 业务逻辑层，处理具体的业务逻辑
- **model**: 数据访问层，封装数据库操作
- **biz**: 业务工具层，包含错误处理、JWT 生成等

### 前端架构

- **api.js**: 封装所有 API 调用，统一处理请求和响应
- **app.js**: 应用主逻辑，处理页面交互和状态管理
- **style.css**: 样式文件，使用现代 CSS 设计

## 注意事项

1. 密码存储：当前实现中密码未加密，生产环境应使用 bcrypt 等加密算法
2. 文件上传：当前上传功能为简化实现，实际项目中应使用 multipart/form-data 处理文件上传
3. 音频时长：当前未实现音频时长解析，需要集成音频处理库
4. CORS：如果前后端分离部署，需要配置 CORS 允许跨域请求

## 开发建议

1. 添加文件上传功能，支持真实的音频文件上传
2. 集成音频处理库，自动解析音频时长和元数据
3. 添加音乐搜索功能
4. 添加音乐分类和标签功能
5. 优化前端性能，使用虚拟滚动处理大量数据
6. 添加音乐播放历史记录
7. 实现播放列表功能

## 许可证

MIT License
