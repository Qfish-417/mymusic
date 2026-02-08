package music

import (
	"context"
	"mymusic/internal/biz"
	"mymusic/internal/svc"
	"mymusic/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteMusicLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteMusicLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteMusicLogic {
	return &DeleteMusicLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteMusicLogic) DeleteMusic(req *types.DeleteMusicReq) error {
	// 校验管理员权限
	role, ok := l.ctx.Value("role").(string)
	if !ok || role != "admin" {
		return biz.NoPermission
	}

	musicModel := l.svcCtx.MusicModel
	err := musicModel.Delete(l.ctx, req.ID)
	if err != nil {
		l.Logger.Errorf("删除音乐失败: %v", err)
		return biz.DBError
	}

	return nil
}
