package music

import (
	"context"
	"mymusic/internal/biz"
	"mymusic/internal/svc"
	"mymusic/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateMusicLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateMusicLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateMusicLogic {
	return &UpdateMusicLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateMusicLogic) UpdateMusic(req *types.UpdateMusicReq) error {
	// 校验管理员权限
	role, ok := l.ctx.Value("role").(string)
	if !ok || role != "admin" {
		return biz.NoPermission
	}

	music, err := l.svcCtx.MusicModel.FindOne(l.ctx, req.ID)
	if err != nil {
		l.Logger.Errorf("查询音乐失败: %v", err)
		return biz.DBError
	}

	if req.Title != "" {
		music.Title = req.Title
	}
	if req.Artist != "" {
		music.Artist = req.Artist
	}
	if req.Album != "" {
		music.Album = req.Album
	}
	if req.Lyrics != "" {
		music.Lyrics = req.Lyrics
	}
	if req.Category != "" {
		music.Category = req.Category
	}

	err = l.svcCtx.MusicModel.Update(l.ctx, music)
	if err != nil {
		l.Logger.Errorf("更新音乐失败: %v", err)
		return biz.DBError
	}

	return nil
}
