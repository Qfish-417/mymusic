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

type PreviewCoverLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPreviewCoverLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PreviewCoverLogic {
	return &PreviewCoverLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// PreviewCover 只用于解析音频内嵌封面，不入库
func (l *PreviewCoverLogic) PreviewCover(audio multipart.File, audioHeader *multipart.FileHeader) (resp *types.PreviewCoverResp, err error) {
	// 将上传的音频写入临时文件，然后复用后端已有的 ReadAudioCoverBase64 逻辑
	tmpDir := os.TempDir()
	aExt := filepath.Ext(audioHeader.Filename)
	if aExt == "" {
		aExt = ".mp3"
	}
	tmpPath := filepath.Join(tmpDir, "mymusic_preview_cover"+aExt)

	out, err := os.Create(tmpPath)
	if err != nil {
		l.Logger.Errorf("创建临时文件失败: %v", err)
		return &types.PreviewCoverResp{}, nil
	}
	_, err = io.Copy(out, audio)
	_ = out.Close()
	if err != nil {
		l.Logger.Errorf("写入临时文件失败: %v", err)
		_ = os.Remove(tmpPath)
		return &types.PreviewCoverResp{}, nil
	}
	defer os.Remove(tmpPath)

	dataURI, err := util.ReadAudioCoverBase64(tmpPath)
	if err != nil {
		l.Logger.Errorf("解析封面失败: %v", err)
		return &types.PreviewCoverResp{}, nil
	}

	return &types.PreviewCoverResp{CoverData: dataURI}, nil
}
