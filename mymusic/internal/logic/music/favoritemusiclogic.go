package music

import (
	"context"
	"encoding/json"
	"mymusic/internal/biz"
	"mymusic/internal/model"
	"mymusic/internal/svc"
	"mymusic/internal/types"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type FavoriteMusicLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFavoriteMusicLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FavoriteMusicLogic {
	return &FavoriteMusicLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *FavoriteMusicLogic) FavoriteMusic(req *types.FavoriteMusicReq) (resp *types.FavoriteMusicResp, err error) {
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

	favoriteModel := model.NewMusicFavoriteModel(l.svcCtx.Mysql)
	musicModel := model.NewMusicModel(l.svcCtx.Mysql)

	exists, err := favoriteModel.CheckExists(l.ctx, req.MusicID, userId)
	if err != nil {
		l.Logger.Errorf("检查收藏状态失败: %v", err)
		return nil, biz.DBError
	}

	var isFavorited bool
	if exists {
		// 取消收藏
		err = favoriteModel.Delete(l.ctx, req.MusicID, userId)
		if err != nil {
			l.Logger.Errorf("取消收藏失败: %v", err)
			return nil, biz.DBError
		}
		err = musicModel.IncrementFavoriteCount(l.ctx, req.MusicID, -1)
		isFavorited = false
	} else {
		// 收藏
		_, err = favoriteModel.Insert(l.ctx, &model.MusicFavorite{
			MusicId:   req.MusicID,
			UserId:    userId,
			CreatedAt: time.Now(),
		})
		if err != nil {
			l.Logger.Errorf("收藏失败: %v", err)
			return nil, biz.DBError
		}
		err = musicModel.IncrementFavoriteCount(l.ctx, req.MusicID, 1)
		isFavorited = true
	}

	if err != nil {
		l.Logger.Errorf("更新收藏数失败: %v", err)
		return nil, biz.DBError
	}

	// 获取更新后的收藏数
	music, err := musicModel.FindOne(l.ctx, req.MusicID)
	if err != nil {
		l.Logger.Errorf("查询音乐失败: %v", err)
		return nil, biz.DBError
	}

	return &types.FavoriteMusicResp{
		IsFavorited:   isFavorited,
		FavoriteCount: music.FavoriteCount,
	}, nil
}
