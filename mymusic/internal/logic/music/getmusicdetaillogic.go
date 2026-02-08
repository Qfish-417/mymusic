package music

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

type GetMusicDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetMusicDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMusicDetailLogic {
	return &GetMusicDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetMusicDetailLogic) GetMusicDetail(req *types.MusicDetailReq) (resp *types.MusicDetailResp, err error) {
	musicModel := model.NewMusicModel(l.svcCtx.Mysql)
	music, err := musicModel.FindOne(l.ctx, req.ID)
	if err != nil {
		l.Logger.Errorf("查询音乐失败: %v", err)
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

	musicInfo := types.MusicInfo{
		ID:            music.Id,
		Title:         music.Title,
		Artist:        music.Artist,
		Album:         music.Album,
		FilePath:      music.FilePath,
		CoverPath:     music.CoverPath,
		Lyrics:        music.Lyrics,
		Duration:      music.Duration,
		PlayCount:     music.PlayCount,
		LikeCount:     music.LikeCount,
		FavoriteCount: music.FavoriteCount,
		UploadUserId:  music.UploadUserId,
		CreatedAt:     music.CreatedAt.Format("2006-01-02 15:04:05"),
	}

	if userID > 0 {
		likeModel := model.NewMusicLikeModel(l.svcCtx.Mysql)
		exists, _ := likeModel.CheckExists(l.ctx, music.Id, userID)
		musicInfo.IsLiked = exists

		favoriteModel := model.NewMusicFavoriteModel(l.svcCtx.Mysql)
		exists, _ = favoriteModel.CheckExists(l.ctx, music.Id, userID)
		musicInfo.IsFavorited = exists
	}

	// 获取评论
	commentModel := model.NewCommentModel(l.svcCtx.Mysql)
	comments, err := commentModel.FindByMusicID(l.ctx, req.ID)
	if err != nil {
		// 无评论不属于错误
		if errors.Is(err, model.ErrNotFound) || errors.Is(err, sql.ErrNoRows) {
			comments = []*model.Comment{}
		} else {
		l.Logger.Errorf("查询评论失败: %v", err)
		comments = []*model.Comment{}
		}
	}

	commentList := make([]types.CommentInfo, 0, len(comments))
	userModel := model.NewAdminModel(l.svcCtx.Mysql)
	for _, c := range comments {
		user, _ := userModel.FindOne(l.ctx, uint64(c.UserId))
		username := ""
		if user != nil {
			username = user.User
		}
		commentList = append(commentList, types.CommentInfo{
			ID:        c.Id,
			MusicID:   c.MusicId,
			UserID:    c.UserId,
			Username:  username,
			Content:   c.Content,
			CreatedAt: c.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	// 增加播放次数
	_ = musicModel.IncrementPlayCount(l.ctx, req.ID)

	return &types.MusicDetailResp{
		Music:    musicInfo,
		Comments: commentList,
	}, nil
}
