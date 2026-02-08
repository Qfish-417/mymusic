package music

import (
	"context"
	"errors"
	"strings"

	"mymusic/internal/biz"
	"mymusic/internal/model"
	"mymusic/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type LyricsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLyricsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LyricsLogic {
	return &LyricsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Lyrics now reads lyrics directly from the database for better performance.
func (l *LyricsLogic) Lyrics(id int64) (string, error) {
	musicModel := model.NewMusicModel(l.svcCtx.Mysql)
	m, err := musicModel.FindOne(l.ctx, id)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return "", biz.NewError(404, "Music not found")
		}
		return "", err
	}

	if lyrics := strings.TrimSpace(m.Lyrics); lyrics != "" {
		return lyrics, nil
	}

	return "暂无歌词资源", nil
}
