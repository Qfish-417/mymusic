package music

import (
	"fmt"
	"mymusic/internal/biz"
	"mymusic/internal/model"
	"mymusic/internal/svc"
	"net/http"
	"os"
	"path/filepath"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func DownloadMusicHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID int64 `path:"id"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		musicModel := model.NewMusicModel(svcCtx.Mysql)
		music, err := musicModel.FindOne(r.Context(), req.ID)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, biz.DBError)
			return
		}

		filePath := music.FilePath
		// 如果路径是相对路径，转换为绝对路径
		if !filepath.IsAbs(filePath) {
			// 尝试多个可能的路径
			possiblePaths := []string{
				filepath.Join(".", filePath),
				filepath.Join("uploads", "music", filepath.Base(filePath)),
				filePath,
			}
			var found bool
			for _, p := range possiblePaths {
				if _, err := os.Stat(p); err == nil {
					filePath = p
					found = true
					break
				}
			}
			if !found {
				filePath = filepath.Join(".", filePath)
			}
		}

		file, err := os.Open(filePath)
		if err != nil {
			logx.Errorf("打开文件失败: %v", err)
			httpx.ErrorCtx(r.Context(), w, biz.NewError(10200, "文件不存在"))
			return
		}
		defer file.Close()

		fileInfo, err := file.Stat()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, biz.NewError(10201, "获取文件信息失败"))
			return
		}

		w.Header().Set("Content-Type", "audio/mpeg")
		w.Header().Set("Content-Disposition", "attachment; filename="+music.Title+".mp3")
		w.Header().Set("Content-Length", fmt.Sprintf("%d", fileInfo.Size()))

		http.ServeContent(w, r, music.Title+".mp3", fileInfo.ModTime(), file)
	}
}
