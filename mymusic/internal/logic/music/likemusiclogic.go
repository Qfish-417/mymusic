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

type LikeMusicLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLikeMusicLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LikeMusicLogic {
	return &LikeMusicLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LikeMusicLogic) LikeMusic(req *types.LikeMusicReq) (resp *types.LikeMusicResp, err error) {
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

	likeModel := model.NewMusicLikeModel(l.svcCtx.Mysql)
	musicModel := model.NewMusicModel(l.svcCtx.Mysql)

	exists, err := likeModel.CheckExists(l.ctx, req.MusicID, userId)
	if err != nil {
		l.Logger.Errorf("检查点赞状态失败: %v", err)
		return nil, biz.DBError
	}

	var isLiked bool
	if exists {
		// 取消点赞
		err = likeModel.Delete(l.ctx, req.MusicID, userId)
		if err != nil {
			l.Logger.Errorf("取消点赞失败: %v", err)
			return nil, biz.DBError
		}
		err = musicModel.IncrementLikeCount(l.ctx, req.MusicID, -1)
		isLiked = false
	} else {
		// 点赞
		_, err = likeModel.Insert(l.ctx, &model.MusicLike{
			MusicId:   req.MusicID,
			UserId:    userId,
			CreatedAt: time.Now(),
		})
		if err != nil {
			l.Logger.Errorf("点赞失败: %v", err)
			return nil, biz.DBError
		}
		err = musicModel.IncrementLikeCount(l.ctx, req.MusicID, 1)
		isLiked = true
	}

	if err != nil {
		l.Logger.Errorf("更新点赞数失败: %v", err)
		return nil, biz.DBError
	}

	// 获取更新后的点赞数
	music, err := musicModel.FindOne(l.ctx, req.MusicID)
	if err != nil {
		l.Logger.Errorf("查询音乐失败: %v", err)
		return nil, biz.DBError
	}

	return &types.LikeMusicResp{
		IsLiked:   isLiked,
		LikeCount: music.LikeCount,
	}, nil
}
