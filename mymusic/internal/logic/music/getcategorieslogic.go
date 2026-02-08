package music

import (
	"context"

	"mymusic/internal/model"
	"mymusic/internal/svc"
	"mymusic/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCategoriesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetCategoriesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCategoriesLogic {
	return &GetCategoriesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCategoriesLogic) GetCategories() (resp *types.CategoriesResp, err error) {
	musicModel := model.NewMusicModel(l.svcCtx.Mysql)
	categories, err := musicModel.FindAllCategories(l.ctx)
	if err != nil {
		return nil, err
	}

	return &types.CategoriesResp{
		Categories: categories,
	}, nil
}
