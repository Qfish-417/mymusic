package music

import (
	"mymusic/internal/biz"
	"net/http"

	"mymusic/internal/logic/music"
	"mymusic/internal/svc"
	"mymusic/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func UploadMusicHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// multipart/form-data: audio(必传), cover(可选), title/artist/album/lyrics/category
		if err := r.ParseMultipartForm(64 << 20); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		req := types.UploadMusicReq{
			Title:    r.FormValue("title"),
			Artist:   r.FormValue("artist"),
			Album:    r.FormValue("album"),
			Lyrics:   r.FormValue("lyrics"),
			Category: r.FormValue("category"),
		}
		audio, audioHeader, err := r.FormFile("audio")
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		defer audio.Close()
		cover, coverHeader, _ := r.FormFile("cover")
		if cover != nil {
			defer cover.Close()
		}

		l := music.NewUploadMusicLogic(r.Context(), svcCtx)
		resp, err := l.UploadMusic(&req, audio, audioHeader, cover, coverHeader)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, biz.Success(resp))
		}
	}
}
