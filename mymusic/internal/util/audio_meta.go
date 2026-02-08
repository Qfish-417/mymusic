package util

import (
	"bytes"
	"encoding/base64"
	"os"

	"github.com/dhowden/tag"
)

type AudioMeta struct {
	Title  string
	Artist string
	Album  string
	Lyrics string
}

// ReadAudioMeta 从本地音频文件中解析标题/歌手/专辑标签。
// 如果解析失败，返回空的 AudioMeta 和错误。
func ReadAudioMeta(path string) (AudioMeta, error) {
	f, err := os.Open(path)
	if err != nil {
		return AudioMeta{}, err
	}
	defer f.Close()

	m, err := tag.ReadFrom(f)
	if err != nil {
		return AudioMeta{}, err
	}

	meta := AudioMeta{
		Title:  m.Title(),
		Artist: m.Artist(),
		Album:  m.Album(),
		Lyrics: m.Lyrics(),
	}

	return meta, nil
}

// ReadAudioCoverBase64 从音频文件中提取内嵌封面图，返回 base64 编码的数据 URI（如 data:image/jpeg;base64,...）。
// 如果没有封面或解析失败，返回空字符串和错误。
func ReadAudioCoverBase64(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	m, err := tag.ReadFrom(f)
	if err != nil {
		return "", err
	}

	picture := m.Picture()
	if picture == nil || len(picture.Data) == 0 {
		return "", nil
	}

	mimeType := picture.MIMEType
	if mimeType == "" {
		mimeType = "image/jpeg"
	}

	buf := bytes.NewBuffer(nil)
	_, _ = buf.Write(picture.Data)
	b64 := base64.StdEncoding.EncodeToString(buf.Bytes())
	dataURI := "data:" + mimeType + ";base64," + b64
	return dataURI, nil
}
