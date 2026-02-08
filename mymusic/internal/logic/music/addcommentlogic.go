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

type AddCommentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAddCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddCommentLogic {
	return &AddCommentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddCommentLogic) AddComment(req *types.AddCommentReq) (resp *types.AddCommentResp, err error) {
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

	commentModel := model.NewCommentModel(l.svcCtx.Mysql)
	comment := &model.Comment{
		MusicId:   req.MusicID,
		UserId:    userId,
		Content:   req.Content,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	result, err := commentModel.Insert(l.ctx, comment)
	if err != nil {
		l.Logger.Errorf("插入评论失败: %v", err)
		return nil, biz.DBError
	}

	id, _ := result.LastInsertId()
	comment.Id = id

	// 获取用户名
	userModel := model.NewAdminModel(l.svcCtx.Mysql)
	user, _ := userModel.FindOne(l.ctx, uint64(userId))
	username := ""
	if user != nil {
		username = user.User
	}

	return &types.AddCommentResp{
		Comment: types.CommentInfo{
			ID:        comment.Id,
			MusicID:   comment.MusicId,
			UserID:    comment.UserId,
			Username:  username,
			Content:   comment.Content,
			CreatedAt: comment.CreatedAt.Format("2006-01-02 15:04:05"),
		},
	}, nil
}
