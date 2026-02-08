package music

import (
	"context"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"

	"mymusic/internal/svc"
	"mymusic/internal/types"
	"mymusic/internal/util"

	"github.com/zeromicro/go-zero/core/logx"
)

type PreviewMetaLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPreviewMetaLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PreviewMetaLogic {
	return &PreviewMetaLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// PreviewMeta 只用于解析 MP3 标签，不入库
func (l *PreviewMetaLogic) PreviewMeta(audio multipart.File, audioHeader *multipart.FileHeader) (resp *types.PreviewMetaResp, err error) {
	// 将上传的音频写入临时文件，然后复用后端已有的 ReadAudioMeta 逻辑
	tmpDir := os.TempDir()
	// 使用原始文件名的后缀，避免某些解析库依赖扩展名
	aExt := filepath.Ext(audioHeader.Filename)
	if aExt == "" {
		aExt = ".mp3"
	}
	tmpPath := filepath.Join(tmpDir, "mymusic_preview_meta"+aExt)

	out, err := os.Create(tmpPath)
	if err != nil {
		l.Logger.Errorf("创建临时文件失败: %v", err)
		return &types.PreviewMetaResp{}, nil
	}
	_, err = io.Copy(out, audio)
	_ = out.Close()
	if err != nil {
		l.Logger.Errorf("写入临时文件失败: %v", err)
		_ = os.Remove(tmpPath)
		return &types.PreviewMetaResp{}, nil
	}
	defer os.Remove(tmpPath)

	meta, err := util.ReadAudioMeta(tmpPath)
	if err != nil {
		l.Logger.Errorf("解析音频标签失败: %v", err)
		return &types.PreviewMetaResp{}, nil
	}

	return &types.PreviewMetaResp{
		Title:  meta.Title,
		Artist: meta.Artist,
		Album:  meta.Album,
		Lyrics: meta.Lyrics,
	}, nil
}
