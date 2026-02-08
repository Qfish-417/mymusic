// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package acount

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"mymusic/internal/biz"
	"mymusic/internal/model"

	"mymusic/internal/svc"
	"mymusic/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserInfoLogic {
	return &GetUserInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserInfoLogic) GetUserInfo() (resp *types.UserInfoResp, err error) {
	userIdVal := l.ctx.Value("userId")
	if userIdVal == nil {
		return nil, biz.TokenError
	}

	var userId int64
	switch v := userIdVal.(type) {
	case json.Number:
		userId, err = v.Int64()
		if err != nil {
			return nil, biz.TokenError
		}
	case float64:
		userId = int64(v)
	case int64:
		userId = v
	case int:
		userId = int64(v)
	default:
		return nil, biz.TokenError
	}

	ud := uint64(userId)
	userModel := model.NewAdminModel(l.svcCtx.Mysql)
	user, err := userModel.FindOne(l.ctx, ud)
	if err != nil && (errors.Is(err, model.ErrNotFound) || errors.Is(err, sql.ErrNoRows)) {
		return nil, biz.TokenError
	}
	if err != nil {
		l.Logger.Errorf("查询用户失败", err)
		return nil, biz.DBError
	}

	return &types.UserInfoResp{
		Id:        user.Id,
		Username:  user.User,
		AvatarUrl: user.AvatarUrl,
		Role:      user.Role,
	}, nil
}
