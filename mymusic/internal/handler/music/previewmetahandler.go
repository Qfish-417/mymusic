package music

import (
	"mymusic/internal/biz"
	"net/http"

	logic "mymusic/internal/logic/music"
	"mymusic/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// PreviewMetaHandler 仅用于预解析 MP3 标签，不入库
func PreviewMetaHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		audio, audioHeader, err := r.FormFile("audio")
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		defer audio.Close()

		l := logic.NewPreviewMetaLogic(r.Context(), svcCtx)
		resp, err := l.PreviewMeta(audio, audioHeader)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, biz.Success(resp))
		}
	}
}
