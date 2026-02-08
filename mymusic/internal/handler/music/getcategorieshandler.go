package music

import (
	"net/http"

	"mymusic/internal/biz"
	"mymusic/internal/logic/music"
	"mymusic/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetCategoriesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := music.NewGetCategoriesLogic(r.Context(), svcCtx)
		resp, err := l.GetCategories()

		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, biz.Success(resp))
		}
	}
}
