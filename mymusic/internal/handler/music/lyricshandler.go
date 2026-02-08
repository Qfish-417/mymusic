package music

import (
	"net/http"
	"strconv"
	"strings"

	logic "mymusic/internal/logic/music"
	"mymusic/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func LyricsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// /v1/music/:id/lyrics
		idStr := strings.TrimPrefix(r.URL.Path, "/v1/music/")
		idStr = strings.TrimSuffix(idStr, "/lyrics")
		idStr = strings.Trim(idStr, "/")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewLyricsLogic(r.Context(), svcCtx)
		text, err := l.Lyrics(id)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte(text))
	}
}
