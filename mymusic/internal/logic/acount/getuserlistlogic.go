package acount

import (
	"context"
	"mymusic/internal/biz"
	"mymusic/internal/svc"
	"mymusic/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserListLogic {
	return &GetUserListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserListLogic) GetUserList() (resp *types.UserListResp, err error) {
	// 校验管理员权限
	role, ok := l.ctx.Value("role").(string)
	if !ok || role != "admin" {
		return nil, biz.NoPermission
	}

	users, err := l.svcCtx.AdminModel.FindList(l.ctx, "user")
	if err != nil {
		l.Logger.Errorf("获取用户列表失败: %v", err)
		return nil, biz.DBError
	}

	list := make([]types.UserInfoResp, 0, len(users))
	for _, u := range users {
		list = append(list, types.UserInfoResp{
			Id:        u.Id,
			Username:  u.User,
			AvatarUrl: u.AvatarUrl,
			Role:      u.Role,
		})
	}

	return &types.UserListResp{List: list}, nil
}
