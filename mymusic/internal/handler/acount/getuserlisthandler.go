package acount

import (
	"net/http"

	"mymusic/internal/logic/acount"
	"mymusic/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetUserListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := acount.NewGetUserListLogic(r.Context(), svcCtx)
		resp, err := l.GetUserList()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
