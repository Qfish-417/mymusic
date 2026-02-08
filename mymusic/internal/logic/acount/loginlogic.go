// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package acount

import (
	"context"
	"mymusic/internal/biz"
	"mymusic/internal/model"
	"strconv"
	"time"

	"mymusic/internal/svc"
	"mymusic/internal/types"
	"mymusic/internal/util"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginReq) (resp *types.LoginResp, err error) {
	// 效验用户是否存在
	userModel := model.NewAdminModel(l.svcCtx.Mysql)
	user, err := userModel.FindByUser(l.ctx, req.Username)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, biz.UserNameAndPwdError
		}
		l.Logger.Errorf("查询用户失败: %v", err)
		return nil, biz.DBError
	}

	// 校验加密后的密码
	if !util.CheckPasswordHash(req.Password, user.Password) {
		return nil, biz.UserNameAndPwdError
	}

	// 生成token
	secret := l.svcCtx.Config.Auth.Secret
	expire := l.svcCtx.Config.Auth.Expire
	token, err := biz.GetJwtToken(secret, time.Now().Unix(), expire, user.Id, user.Role)
	ud := int64(user.Id)
	if err != nil {
		return nil, biz.TokenError
	}
	//一般会把token存入redis里面
	err = l.svcCtx.Redis.SetexCtx(l.ctx, "token:"+token, strconv.FormatInt(ud, 10), int(expire))
	if err != nil {
		return nil, biz.RedisError
	}
	resp = &types.LoginResp{
		Token: token,
	}
	return
}
