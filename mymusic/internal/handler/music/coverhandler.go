package music

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"mymusic/internal/model"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/dhowden/tag"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"

	"mymusic/internal/biz"
	"mymusic/internal/svc"
	"mymusic/internal/util"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func CoverHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Note: go-zero's default router might not support this path extraction well.
		// Using standard library for robustness.
		idStr := strings.TrimPrefix(r.URL.Path, "/v1/music/")
		idStr = strings.TrimSuffix(idStr, "/cover")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, biz.NewError(400, "Invalid music ID"))
			return
		}

		musicModel := model.NewMusicModel(svcCtx.Mysql)
		m, err := musicModel.FindOne(r.Context(), id)
		if err != nil {
			if errors.Is(err, model.ErrNotFound) {
				httpx.ErrorCtx(r.Context(), w, biz.NewError(404, "Music not found"))
			} else {
				httpx.ErrorCtx(r.Context(), w, err)
			}
			return
		}

		// Try to extract embedded picture from the mp3 file
		if m.FilePath != "" {
			relPath := strings.TrimPrefix(m.FilePath, "/uploads/")
			absPath := filepath.Join(util.GetUploadsDir(), relPath)

			f, err := os.Open(absPath)
			if err == nil {
				defer f.Close()
				tags, err_tag := tag.ReadFrom(f)
				if err_tag == nil && tags.Picture() != nil {
					pic := tags.Picture()
					w.Header().Set("Content-Type", pic.MIMEType)
					w.Header().Set("Cache-Control", "public, max-age=86400")
					_, _ = w.Write(pic.Data)
					logx.WithContext(r.Context()).Infof("Serving embedded cover for music ID: %d", id)
					return
				} else if err_tag != nil {
					logx.WithContext(r.Context()).Errorf("Failed to read tags for music ID %d: %v", id, err_tag)
				}
			} else {
				logx.WithContext(r.Context()).Errorf("Failed to open music file for music ID %d at path %s: %v", id, absPath, err)
			}
		}

		// Fallback to generated default cover
		logx.WithContext(r.Context()).Infof("Serving default generated cover for music ID: %d", id)
		imgBytes, contentType := renderDefaultCover512(m.Title)
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write(imgBytes)
	}
}

func renderDefaultCover512(title string) ([]byte, string) {
	const size = 512
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	// Background
	bg := image.NewUniform(color.RGBA{R: 240, G: 247, B: 255, A: 255})
	draw.Draw(img, img.Bounds(), bg, image.Point{}, draw.Src)

	// Decorative bar
	bar := image.NewUniform(color.RGBA{R: 37, G: 99, B: 235, A: 50})
	draw.Draw(img, image.Rect(0, 0, size, 190), bar, image.Point{}, draw.Over)

	// Draw title text
	lines := wrapTwoLines(title, 30)
	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(color.RGBA{R: 15, G: 23, B: 42, A: 255}),
		Face: basicfont.Face7x13,
		Dot:  fixed.P(48, 280),
	}

	for _, line := range lines {
		d.DrawString(line)
		d.Dot.Y += d.Face.Metrics().Height * 2
	}

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes(), "image/png"
}

func wrapTwoLines(s string, maxCharsPerLine int) []string {
	if s == "" {
		return []string{""}
	}
	r := []rune(s)
	if len(r) <= maxCharsPerLine {
		return []string{string(r)}
	}

	// Find a good split point
	split := maxCharsPerLine
	lastSpace := strings.LastIndex(string(r[:maxCharsPerLine]), " ")
	if lastSpace > maxCharsPerLine/2 {
		split = lastSpace
	}

	line1 := string(r[:split])
	line2 := string(r[split:])
	if len([]rune(line2)) > maxCharsPerLine {
		line2 = string([]rune(line2)[:maxCharsPerLine-1]) + "…"
	}

	return []string{strings.TrimSpace(line1), strings.TrimSpace(line2)}
}
