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

type GetMyFavoritesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetMyFavoritesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMyFavoritesLogic {
	return &GetMyFavoritesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetMyFavoritesLogic) GetMyFavorites(req *types.MyFavoritesReq) (resp *types.MyFavoritesResp, err error) {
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

	musicModel := model.NewMusicModel(l.svcCtx.Mysql)
	musics, total, err := musicModel.FindFavoritesByUserID(l.ctx, userId, req.Page, req.PageSize)
	if err != nil {
		l.Logger.Errorf("查询收藏列表失败: %v", err)
		return nil, biz.DBError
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
			IsLiked:       false,
			IsFavorited:   true, // 收藏列表中的都是已收藏的
		}

		likeModel := model.NewMusicLikeModel(l.svcCtx.Mysql)
		exists, _ := likeModel.CheckExists(l.ctx, m.Id, userId)
		musicInfo.IsLiked = exists

		list = append(list, musicInfo)
	}

	return &types.MyFavoritesResp{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}
