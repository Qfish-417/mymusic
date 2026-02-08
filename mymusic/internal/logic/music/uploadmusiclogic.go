package music

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"mymusic/internal/biz"
	"mymusic/internal/model"
	"mymusic/internal/svc"
	"mymusic/internal/types"
	"mymusic/internal/util"

	"github.com/zeromicro/go-zero/core/logx"
)

type UploadMusicLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUploadMusicLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadMusicLogic {
	return &UploadMusicLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func safeFileStem(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "music"
	}

	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	s = strings.Trim(b.String(), "_-")
	if len([]rune(s)) > 60 {
		r := []rune(s)
		s = string(r[:60])
	}
	if s == "" {
		return "music"
	}
	return s
}

func (l *UploadMusicLogic) UploadMusic(req *types.UploadMusicReq, audio multipart.File, audioHeader *multipart.FileHeader, cover multipart.File, coverHeader *multipart.FileHeader) (resp *types.UploadMusicResp, err error) {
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

	baseDir := util.GetUploadsDir()
	uploadDir := filepath.Join(baseDir, "music")
	coverDir := filepath.Join(baseDir, "covers")
	_ = os.MkdirAll(uploadDir, 0755)
	_ = os.MkdirAll(coverDir, 0755)
	l.Logger.Infof("uploads base dir: %s", baseDir)

	stem := safeFileStem(req.Title)
	aExt := filepath.Ext(audioHeader.Filename)
	if aExt == "" {
		aExt = ".mp3"
	}
	fileName := fmt.Sprintf("%d_%s%s", time.Now().Unix(), stem, aExt)
	absAudioPath := filepath.Join(uploadDir, fileName)

	out, err := os.Create(absAudioPath)
	if err != nil {
		l.Logger.Errorf("创建音频文件失败: %v", err)
		return nil, biz.DBError
	}
	_, err = io.Copy(out, audio)
	_ = out.Close()
	if err != nil {
		l.Logger.Errorf("保存音频文件失败: %v", err)
		return nil, biz.DBError
	}
	if fi, err := os.Stat(absAudioPath); err != nil || fi.Size() == 0 {
		l.Logger.Errorf("音频文件写入失败: %v", err)
		return nil, biz.DBError
	} else {
		l.Logger.Infof("音频文件已保存: %s (size=%d)", absAudioPath, fi.Size())
	}

	// 保存完音频后，尝试在后端解析 MP3 标签，自动补全标题/歌手/专辑
	if meta, errMeta := util.ReadAudioMeta(absAudioPath); errMeta == nil {
		// 标题：如果前端没填，则使用 MP3 标签
		if strings.TrimSpace(req.Title) == "" && strings.TrimSpace(meta.Title) != "" {
			req.Title = meta.Title
		}
		// 歌手：如果前端没填，或者是占位符 "Unknown"，则使用 MP3 标签
		artist := strings.TrimSpace(req.Artist)
		if (artist == "" || strings.EqualFold(artist, "Unknown")) && strings.TrimSpace(meta.Artist) != "" {
			req.Artist = meta.Artist
		}
		// 专辑：如果前端没填，则使用 MP3 标签
		if strings.TrimSpace(req.Album) == "" && strings.TrimSpace(meta.Album) != "" {
			req.Album = meta.Album
		}
	} else {
		l.Logger.Errorf("解析音频标签失败: %v", errMeta)
	}

	// 打印一下本次上传收到的最终字段（包含后端补全后的），便于排查问题
	l.Logger.Infof("UploadMusic final fields: title=%q, artist=%q, album=%q, category=%q", req.Title, req.Artist, req.Album, req.Category)

	coverUrl := ""
	if cover != nil && coverHeader != nil {
		cExt := filepath.Ext(coverHeader.Filename)
		if cExt == "" {
			cExt = ".jpg"
		}
		coverName := fmt.Sprintf("%d_%s%s", time.Now().Unix(), stem, cExt)
		absCoverPath := filepath.Join(coverDir, coverName)
		cOut, cErr := os.Create(absCoverPath)
		if cErr == nil {
			_, cErr = io.Copy(cOut, cover)
			_ = cOut.Close()
		}
		if cErr != nil {
			l.Logger.Errorf("保存封面失败: %v", cErr)
		} else {
			coverUrl = "/uploads/covers/" + coverName
		}
	}

	fileUrl := "/uploads/music/" + fileName

	musicModel := model.NewMusicModel(l.svcCtx.Mysql)
	m := &model.Music{
		Title:         req.Title,
		Artist:        req.Artist,
		Album:         req.Album,
		Category:      req.Category,
		FilePath:      fileUrl,
		CoverPath:     coverUrl,
		Lyrics:        req.Lyrics,
		Duration:      0,
		PlayCount:     0,
		LikeCount:     0,
		FavoriteCount: 0,
		UploadUserId:  userId,
	}

	result, err := musicModel.Insert(l.ctx, m)
	if err != nil {
		l.Logger.Errorf("插入音乐失败: %v", err)
		return nil, biz.DBError
	}
	id, _ := result.LastInsertId()

	return &types.UploadMusicResp{
		ID:        id,
		FilePath:  fileUrl,
		CoverPath: coverUrl,
		Title:     req.Title,
		Artist:    req.Artist,
		Album:     req.Album,
		Category:  req.Category,
	}, nil
}
