// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package acount

import (
	"context"
	"errors"
	"mymusic/internal/biz"
	"mymusic/internal/model"
	"time"

	"mymusic/internal/svc"
	"mymusic/internal/types"
	"mymusic/internal/util"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegisterLogic) Register(req *types.RegisterReq) (resp *types.RegisterResp, err error) {
	// todo: add your logic here and delete this line
	//根据用户名查询是否存在，存在返回错误
	usermodel := model.NewAdminModel(l.svcCtx.Mysql)
	user, err := usermodel.FindByUser(l.ctx, req.Username)
	if err != nil && !errors.Is(err, model.ErrNotFound) {
		l.Logger.Error("用户查询失败", err)
		return nil, biz.DBError
	}

	if user != nil {
		return nil, biz.AlreadyRegistered
	}

	hashedPassword, err := util.HashPassword(req.Password)
	if err != nil {
		l.Logger.Errorf("密码加密失败: %v", err)
		return nil, biz.DBError
	}

	_, err = usermodel.Insert(l.ctx, &model.Admin{
		User:      req.Username,
		Password:  hashedPassword, // 已加密
		Role:      "user",
		AvatarUrl: "", // 确保必填字段有值
		CreatedAt: time.Now(),
	})
	if err != nil {
		l.Logger.Errorf("注册插入数据库失败: %v", err)
		return nil, biz.DBError
	}

	return

}
