// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"goproject/mymusic/internal/svc"
	"goproject/mymusic/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type MymusicLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMymusicLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MymusicLogic {
	return &MymusicLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *MymusicLogic) Mymusic(req *types.Request) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line

	return
}
