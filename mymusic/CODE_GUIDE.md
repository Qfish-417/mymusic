# 代码编写指南

本文档详细说明项目的代码结构、编写规范和实现方式，帮助开发者理解和扩展项目。

## 目录结构说明

### 后端代码结构

```
internal/
├── biz/                    # 业务工具层
│   ├── code.go            # 错误码定义
│   ├── error.go           # 错误类型定义
│   ├── jwt.go             # JWT Token 生成
│   └── result.go          # 统一响应格式封装
├── config/                 # 配置结构
│   └── config.go          # 配置结构体定义
├── db/                     # 数据库连接
│   ├── mysql.go           # MySQL 连接初始化
│   └── redis.go           # Redis 连接初始化
├── handler/                # HTTP 处理器层
│   ├── acount/            # 账户相关处理器
│   │   ├── loginhandler.go
│   │   ├── registerhandler.go
│   │   └── getuserinfohandler.go
│   └── music/             # 音乐相关处理器
│       ├── getmusiclisthandler.go
│       ├── getmusicdetailhandler.go
│       ├── uploadmusichandler.go
│       ├── likemusichandler.go
│       ├── favoritemusichandler.go
│       ├── addcommenthandler.go
│       ├── getmyfavoriteshandler.go
│       └── downloadmusichandler.go
├── logic/                  # 业务逻辑层
│   ├── acount/            # 账户相关逻辑
│   │   ├── loginlogic.go
│   │   ├── registerlogic.go
│   │   └── getuserinfologic.go
│   └── music/              # 音乐相关逻辑
│       ├── getmusiclistlogic.go
│       ├── getmusicdetaillogic.go
│       ├── uploadmusiclogic.go
│       ├── likemusiclogic.go
│       ├── favoritemusiclogic.go
│       ├── addcommentlogic.go
│       └── getmyfavoriteslogic.go
├── model/                  # 数据模型层
│   ├── adminmodel.go      # 用户模型（自定义方法）
│   ├── adminmodel_gen.go  # 用户模型（自动生成）
│   ├── musicmodel.go      # 音乐模型
│   ├── musiclikemodel.go  # 点赞模型
│   ├── musicfavoritemodel.go # 收藏模型
│   ├── commentmodel.go    # 评论模型
│   ├── music.sql          # 音乐相关表 SQL
│   └── vars.go            # 模型通用变量
├── svc/                    # 服务上下文
│   └── servicecontext.go  # 服务上下文结构
└── types/                  # 类型定义
    └── types.go           # API 请求/响应类型
```

### 前端代码结构

```
frontend/
├── index.html             # 主页面
├── css/
│   └── style.css         # 样式文件
└── js/
    ├── api.js            # API 调用封装
    └── app.js            # 应用主逻辑
```

## 代码编写规范

### 1. Handler 层（HTTP 处理器）

Handler 层负责：
- 解析 HTTP 请求参数
- 调用 Logic 层处理业务逻辑
- 返回 HTTP 响应

**编写规范：**
```go
package music

import (
    "mymusic/internal/biz"
    "net/http"
    "mymusic/internal/logic/music"
    "mymusic/internal/svc"
    "mymusic/internal/types"
    "github.com/zeromicro/go-zero/rest/httpx"
)

func GetMusicListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        // 1. 解析请求参数
        var req types.MusicListReq
        if err := httpx.Parse(r, &req); err != nil {
            httpx.ErrorCtx(r.Context(), w, err)
            return
        }

        // 2. 创建 Logic 实例并调用
        l := music.NewGetMusicListLogic(r.Context(), svcCtx)
        resp, err := l.GetMusicList(&req)
        
        // 3. 处理响应
        if err != nil {
            httpx.ErrorCtx(r.Context(), w, err)
        } else {
            httpx.OkJsonCtx(r.Context(), w, biz.Success(resp))
        }
    }
}
```

**要点：**
- Handler 只负责参数解析和响应返回，不包含业务逻辑
- 使用 `httpx.Parse` 解析请求参数
- 使用 `biz.Success` 封装成功响应
- 错误通过 `httpx.ErrorCtx` 返回

### 2. Logic 层（业务逻辑）

Logic 层负责：
- 实现具体的业务逻辑
- 调用 Model 层进行数据操作
- 处理业务规则和验证

**编写规范：**
```go
package music

import (
    "context"
    "mymusic/internal/biz"
    "mymusic/internal/model"
    "mymusic/internal/svc"
    "mymusic/internal/types"
    "github.com/zeromicro/go-zero/core/logx"
)

type GetMusicListLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewGetMusicListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMusicListLogic {
    return &GetMusicListLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *GetMusicListLogic) GetMusicList(req *types.MusicListReq) (resp *types.MusicListResp, err error) {
    // 1. 获取数据模型
    musicModel := model.NewMusicModel(l.svcCtx.Mysql)
    
    // 2. 调用模型方法查询数据
    musics, total, err := musicModel.FindList(l.ctx, req.Page, req.PageSize)
    if err != nil {
        l.Logger.Errorf("查询音乐列表失败: %v", err)
        return nil, biz.DBError
    }

    // 3. 处理业务逻辑（如检查用户是否点赞、收藏）
    var userID int64 = 0
    if userIdVal := l.ctx.Value("userId"); userIdVal != nil {
        // JWT 解析逻辑
        switch v := userIdVal.(type) {
        case json.Number:
            userID, _ = v.Int64()
        case float64:
            userID = int64(v)
        case int64:
            userID = v
        case int:
            userID = int64(v)
        }
    }

    // 4. 构建响应数据
    list := make([]types.MusicInfo, 0, len(musics))
    for _, m := range musics {
        musicInfo := types.MusicInfo{
            ID:            m.Id,
            Title:         m.Title,
            // ... 其他字段
        }
        
        // 检查用户是否点赞、收藏
        if userID > 0 {
            likeModel := model.NewMusicLikeModel(l.svcCtx.Mysql)
            exists, _ := likeModel.CheckExists(l.ctx, m.Id, userID)
            musicInfo.IsLiked = exists
            // ... 检查收藏状态
        }
        
        list = append(list, musicInfo)
    }

    // 5. 返回响应
    return &types.MusicListResp{
        List:     list,
        Total:    total,
        Page:     req.Page,
        PageSize: req.PageSize,
    }, nil
}
```

**要点：**
- Logic 层包含所有业务逻辑
- 使用 `l.Logger` 记录日志
- 使用 `l.ctx` 获取上下文信息（如用户ID）
- 错误返回 `biz.Error` 类型
- JWT 解析需要处理多种类型（json.Number、float64、int64等）

### 3. Model 层（数据访问）

Model 层负责：
- 封装数据库操作
- 提供数据访问方法

**编写规范：**
```go
package model

import (
    "context"
    "fmt"
    "github.com/zeromicro/go-zero/core/stores/sqlx"
)

type (
    musicModel interface {
        FindList(ctx context.Context, page, pageSize int) ([]*Music, int64, error)
        FindOne(ctx context.Context, id int64) (*Music, error)
        Insert(ctx context.Context, data *Music) (sql.Result, error)
        // ... 其他方法
    }

    defaultMusicModel struct {
        conn  sqlx.SqlConn
        table string
    }

    Music struct {
        Id            int64     `db:"id"`
        Title         string    `db:"title"`
        // ... 其他字段
    }
)

func newMusicModel(conn sqlx.SqlConn) *defaultMusicModel {
    return &defaultMusicModel{
        conn:  conn,
        table: "`music`",
    }
}

func (m *defaultMusicModel) FindList(ctx context.Context, page, pageSize int) ([]*Music, int64, error) {
    offset := (page - 1) * pageSize
    query := fmt.Sprintf("select %s from %s order by `created_at` desc limit ? offset ?", musicRows, m.table)
    var resp []*Music
    err := m.conn.QueryCtx(ctx, &resp, query, pageSize, offset)
    if err != nil {
        return nil, 0, err
    }

    // 查询总数
    countQuery := fmt.Sprintf("select count(*) from %s", m.table)
    var total int64
    err = m.conn.QueryRowCtx(ctx, &total, countQuery)
    if err != nil {
        return nil, 0, err
    }

    return resp, total, nil
}

func NewMusicModel(conn sqlx.SqlConn) musicModel {
    return newMusicModel(conn)
}
```

**要点：**
- Model 层只负责数据库操作，不包含业务逻辑
- 使用 `sqlx.SqlConn` 进行数据库操作
- 使用 `QueryCtx` 查询多条记录
- 使用 `QueryRowCtx` 查询单条记录
- 使用 `ExecCtx` 执行更新/插入/删除操作

### 4. JWT 认证处理

**获取用户ID的标准方式：**
```go
func (l *SomeLogic) SomeMethod() error {
    userIdVal := l.ctx.Value("userId")
    if userIdVal == nil {
        return biz.TokenError
    }
    
    var userId int64
    switch v := userIdVal.(type) {
    case json.Number:
        userId, err = v.Int64()
        if err != nil {
            return biz.TokenError
        }
    case float64:
        userId = int64(v)
    case int64:
        userId = v
    case int:
        userId = int64(v)
    default:
        return biz.TokenError
    }
    
    // 使用 userId 进行后续操作
    ...
}
```

### 5. 错误处理

**错误定义（biz/code.go）：**
```go
var (
    DBError             = NewError(10000, "数据库错误")
    AlreadyRegistered   = NewError(10100, "用户已注册")
    UserNameAndPwdError = NewError(10101, "用户名或密码错误")
    TokenError          = NewError(10102, "Token生成失败")
    RedisError          = NewError(10103, "Redis错误")
)
```

**使用方式：**
```go
// Logic 层返回错误
if err != nil {
    return nil, biz.DBError
}

// Handler 层自动处理错误
// 错误会通过 httpx.SetErrorHandler 统一处理
```

### 6. 路由注册

**在 handler/routes.go 中注册路由：**
```go
func RegisterHandlers(server *rest.Server, serverCtx *svc.ServiceContext) {
    // 需要认证的路由
    server.AddRoutes(
        []rest.Route{
            {
                Method:  http.MethodGet,
                Path:    "/music/my/favorites",
                Handler: musicHandler.GetMyFavoritesHandler(serverCtx),
            },
        },
        rest.WithPrefix("/v1"),
        rest.WithJwt(serverCtx.Config.Auth.Secret), // JWT 认证
    )
    
    // 不需要认证的路由
    server.AddRoutes(
        []rest.Route{
            {
                Method:  http.MethodGet,
                Path:    "/music/list",
                Handler: musicHandler.GetMusicListHandler(serverCtx),
            },
        },
        rest.WithPrefix("/v1"),
    )
}
```

## 前端代码编写规范

### 1. API 调用封装（api.js）

**编写规范：**
```javascript
const API_BASE_URL = 'http://localhost:8888/v1';

const api = {
    async getMusicList(page = 1, pageSize = 20) {
        const response = await fetch(`${API_BASE_URL}/music/list?page=${page}&page_size=${pageSize}`);
        const data = await response.json();
        if (data.code === 200) {
            return data.data;
        }
        throw new Error(data.msg || '获取音乐列表失败');
    },
    
    async likeMusic(musicId) {
        const token = localStorage.getItem('token');
        if (!token) {
            throw new Error('请先登录');
        }
        
        const response = await fetch(`${API_BASE_URL}/music/like`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${token}`,
            },
            body: JSON.stringify({ music_id: musicId }),
        });
        const data = await response.json();
        if (data.code === 200) {
            return data.data;
        }
        throw new Error(data.msg || '操作失败');
    },
};
```

**要点：**
- 统一使用 `API_BASE_URL` 作为基础URL
- 需要认证的接口自动添加 `Authorization` 头
- 统一处理响应格式（code、msg、data）
- 错误通过 `throw Error` 抛出

### 2. 应用逻辑（app.js）

**编写规范：**
```javascript
// 初始化
document.addEventListener('DOMContentLoaded', () => {
    checkAuth();
    loadMusicList();
    setupEventListeners();
});

// 检查登录状态
async function checkAuth() {
    const userInfo = await api.getUserInfo();
    if (userInfo) {
        // 更新UI显示登录状态
        document.getElementById('username').textContent = userInfo.username;
        // ...
    }
}

// 加载音乐列表
async function loadMusicList() {
    try {
        const data = await api.getMusicList(currentPage, 20);
        displayMusicList(data.list);
        // 更新分页信息
    } catch (error) {
        alert('加载失败: ' + error.message);
    }
}

// HTML转义（防止XSS）
function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}
```

**要点：**
- 使用 `async/await` 处理异步操作
- 使用 `try/catch` 处理错误
- 用户输入内容使用 `escapeHtml` 转义，防止XSS攻击
- 统一使用 `alert` 或自定义提示显示错误

## 添加新功能的步骤

### 1. 添加新的 API 接口

**步骤：**

1. **定义 API（.api 文件）**
```go
// music.api
type NewFeatureReq {
    Param1 string `json:"param1"`
}

type NewFeatureResp {
    Result string `json:"result"`
}

@server (
    group:  music
    prefix: v1
)
service music-api {
    @handler NewFeature
    post /music/new-feature (NewFeatureReq) returns (NewFeatureResp)
}
```

2. **生成代码**
```bash
goctl api go -api music.api -dir . --style gozero
```

3. **实现 Handler**
```go
// internal/handler/music/newfeaturehandler.go
func NewFeatureHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var req types.NewFeatureReq
        if err := httpx.Parse(r, &req); err != nil {
            httpx.ErrorCtx(r.Context(), w, err)
            return
        }

        l := music.NewNewFeatureLogic(r.Context(), svcCtx)
        resp, err := l.NewFeature(&req)
        if err != nil {
            httpx.ErrorCtx(r.Context(), w, err)
        } else {
            httpx.OkJsonCtx(r.Context(), w, biz.Success(resp))
        }
    }
}
```

4. **实现 Logic**
```go
// internal/logic/music/newfeaturelogic.go
func (l *NewFeatureLogic) NewFeature(req *types.NewFeatureReq) (resp *types.NewFeatureResp, err error) {
    // 实现业务逻辑
    return &types.NewFeatureResp{
        Result: "success",
    }, nil
}
```

5. **注册路由**
在 `handler/routes.go` 中添加路由注册。

### 2. 添加新的数据库表

**步骤：**

1. **创建 SQL 文件**
```sql
-- internal/model/newtable.sql
CREATE TABLE `new_table` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `name` VARCHAR(100) NOT NULL,
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

2. **创建 Model**
参考 `musicmodel.go` 的实现方式创建新的 Model。

3. **在 ServiceContext 中注册**
如果需要，在 `svc/servicecontext.go` 中添加 Model 实例。

## 常见问题和解决方案

### 1. JWT 解析失败

**问题：** `userId` 类型断言失败

**解决：** 使用类型 switch 处理多种类型：
```go
switch v := userIdVal.(type) {
case json.Number:
    userId, _ = v.Int64()
case float64:
    userId = int64(v)
case int64:
    userId = v
case int:
    userId = int64(v)
default:
    return nil, biz.TokenError
}
```

### 2. 数据库查询失败

**问题：** SQL 查询返回错误

**解决：** 
- 检查 SQL 语句是否正确
- 检查字段名是否匹配
- 检查数据类型是否匹配
- 使用 `l.Logger.Errorf` 记录详细错误信息

### 3. 前端跨域问题

**问题：** CORS 错误

**解决：** 
- 在后端添加 CORS 中间件
- 或使用代理服务器
- 或配置浏览器允许跨域（仅开发环境）

### 4. 文件路径问题

**问题：** 文件无法访问

**解决：**
- 使用相对路径时，确保路径正确
- 使用静态文件服务提供文件访问
- 检查文件权限

## 代码优化建议

1. **错误处理**
   - 统一错误码和错误信息
   - 记录详细的错误日志
   - 返回友好的错误提示

2. **性能优化**
   - 使用 Redis 缓存热点数据
   - 优化数据库查询（添加索引）
   - 使用连接池

3. **安全性**
   - 密码加密存储
   - 输入验证和过滤
   - SQL 注入防护（使用参数化查询）
   - XSS 防护（前端转义）

4. **代码质量**
   - 保持代码结构清晰
   - 添加必要的注释
   - 遵循 Go 代码规范
   - 编写单元测试

## 总结

本项目采用 Go-Zero 框架的标准分层架构：
- **Handler 层**：处理 HTTP 请求和响应
- **Logic 层**：实现业务逻辑
- **Model 层**：封装数据库操作
- **前端**：通过 RESTful API 与后端通信

遵循以上规范和步骤，可以高效地开发和维护项目。
