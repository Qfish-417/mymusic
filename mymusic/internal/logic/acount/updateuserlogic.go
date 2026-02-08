package acount

import (
	"context"
	"mymusic/internal/biz"
	"mymusic/internal/svc"
	"mymusic/internal/types"
	"mymusic/internal/util"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserLogic {
	return &UpdateUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateUserLogic) UpdateUser(req *types.UpdateUserReq) error {
	// 校验管理员权限
	role, ok := l.ctx.Value("role").(string)
	if !ok || role != "admin" {
		return biz.NoPermission
	}

	var hashedPassword string
	var err error
	if req.Password != "" {
		hashedPassword, err = util.HashPassword(req.Password)
		if err != nil {
			l.Logger.Errorf("密码加密失败: %v", err)
			return biz.DBError
		}
	}

	err = l.svcCtx.AdminModel.UpdateUser(l.ctx, req.ID, req.Username, hashedPassword)
	if err != nil {
		l.Logger.Errorf("更新用户信息失败: %v", err)
		return biz.DBError
	}

	return nil
}
