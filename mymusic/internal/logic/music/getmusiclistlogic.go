package music

import (
	"context"
	"encoding/json"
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
	musicModel := model.NewMusicModel(l.svcCtx.Mysql)
	musics, total, err := musicModel.FindList(l.ctx, req.Page, req.PageSize, req.Category, req.Keyword)
	if err != nil {
		l.Logger.Errorf("查询音乐列表失败: %v", err)
		return nil, biz.DBError
	}

	var userID int64 = 0
	if userIdVal := l.ctx.Value("userId"); userIdVal != nil {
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

	list := make([]types.MusicInfo, 0, len(musics))
	for _, m := range musics {
		musicInfo := types.MusicInfo{
			ID:            m.Id,
			Title:         m.Title,
			Artist:        m.Artist,
			Album:         m.Album,
			FilePath:      m.FilePath,
			CoverPath:     m.CoverPath,
			Lyrics:        m.Lyrics,
			Duration:      m.Duration,
			PlayCount:     m.PlayCount,
			LikeCount:     m.LikeCount,
			FavoriteCount: m.FavoriteCount,
			UploadUserId:  m.UploadUserId,
			CreatedAt:     m.CreatedAt.Format("2006-01-02 15:04:05"),
		}

		if userID > 0 {
			likeModel := model.NewMusicLikeModel(l.svcCtx.Mysql)
			exists, _ := likeModel.CheckExists(l.ctx, m.Id, userID)
			musicInfo.IsLiked = exists

			favoriteModel := model.NewMusicFavoriteModel(l.svcCtx.Mysql)
			exists, _ = favoriteModel.CheckExists(l.ctx, m.Id, userID)
			musicInfo.IsFavorited = exists
		}

		list = append(list, musicInfo)
	}

	return &types.MusicListResp{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}
