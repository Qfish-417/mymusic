package music

import (
	"mymusic/internal/biz"
	"net/http"

	"mymusic/internal/logic/music"
	"mymusic/internal/svc"
	"mymusic/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetMyFavoritesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MyFavoritesReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := music.NewGetMyFavoritesLogic(r.Context(), svcCtx)
		resp, err := l.GetMyFavorites(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, biz.Success(resp))
		}
	}
}
