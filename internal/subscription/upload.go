package subscription

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/media"
	"github.com/AlonaBot/AlonaBot/sdk/message"
)

const maxMediaBytes = 48 << 20 // 沿用原媒体下载四十八 MiB 上限。

// readMedia 让探测和上传沿用相同的代理、请求预算与响应检查。
func readMedia(ctx context.Context, raw string, settings Settings, probe bool) (content []byte, header string, err error) {
	if err := validateURL(raw); err != nil {
		return nil, "", err
	}
	client, err := settings.client()
	if err != nil {
		return nil, "", err
	}
	defer client.CloseIdleConnections()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, "", err
	}
	request.Header.Set("User-Agent", settings.UserAgent)
	response, err := client.Do(request)
	if err != nil {
		return nil, "", fmt.Errorf("download media: %w", err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if response.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("media origin returned HTTP %d", response.StatusCode)
	}
	if probe {
		// 判出签名即可关闭流，无需等待代理填满 DetectContentType 的 512 字节窗口。
		var buf [512]byte
		for len(content) < len(buf) {
			n, readErr := response.Body.Read(buf[len(content):])
			content = buf[:len(content)+n]
			if readErr != nil && readErr != io.EOF {
				return nil, "", readErr
			}
			if readErr == io.EOF || mediaType("", http.DetectContentType(content), "") != "" {
				break
			}
		}
	} else {
		content, err = io.ReadAll(io.LimitReader(response.Body, maxMediaBytes+1))
	}
	return content, response.Header.Get("Content-Type"), err
}

// upload 下载并校验源媒体，上传为受管引用，保留下载及关闭错误。
func upload(ctx context.Context, item Media, settings Settings) (source message.MediaSource, mime string, err error) {
	content, _, err := readMedia(ctx, item.URL, settings, false)
	if err != nil {
		return message.MediaSource{}, "", err
	}
	if len(content) > maxMediaBytes {
		return message.MediaSource{}, "", fmt.Errorf("media exceeds %d bytes", maxMediaBytes)
	}
	mime = http.DetectContentType(content)
	switch item.Type {
	case mediaImage, mediaAnimation:
		if !strings.HasPrefix(mime, "image/") {
			return message.MediaSource{}, "", fmt.Errorf("expected image, received %s", mime)
		}
	case mediaVideo:
		if !strings.HasPrefix(mime, "video/") {
			return message.MediaSource{}, "", fmt.Errorf("expected video, received %s", mime)
		}
	case mediaAudio:
		if !strings.HasPrefix(mime, "audio/") && !bytes.HasPrefix(content, []byte("OggS")) && !bytes.HasPrefix(content, []byte("fLaC")) {
			return message.MediaSource{}, "", fmt.Errorf("expected audio, received %s", mime)
		}
	}
	ref, err := media.Upload(ctx, bytes.NewReader(content), mime)
	if err != nil {
		return message.MediaSource{}, "", fmt.Errorf("upload media: %w", err)
	}
	return ref.Source(), mime, nil
}

// mediaSegment 按媒体类别构造图片、视频或文件片段，并附上本次说明。
func mediaSegment(item Media, source message.MediaSource, mime, caption string) message.Segment {
	switch item.Type {
	case mediaImage, mediaAnimation:
		if mime == "image/webp" {
			return message.FileSegment{Source: source, Filename: "rss-image.webp", MIME: mime, Caption: caption}
		}
		return message.ImageSegment{Source: source, Caption: caption}
	case mediaVideo:
		return message.VideoSegment{Source: source, Caption: caption}
	default:
		filename := path.Base(strings.Split(item.URL, "?")[0])
		if filename == "." || filename == "/" || filename == "" {
			filename = "rss-audio"
		}
		return message.FileSegment{Source: source, Filename: filename, MIME: mime, Caption: caption}
	}
}

// withoutCaptions 返回去掉媒体说明的消息副本。
func withoutCaptions(chain message.Chain) message.Chain {
	result := make(message.Chain, len(chain))
	for index, segment := range chain {
		switch item := segment.(type) {
		case message.ImageSegment:
			item.Caption = ""
			segment = item
		case message.VideoSegment:
			item.Caption = ""
			segment = item
		case message.FileSegment:
			item.Caption = ""
			segment = item
		}
		result[index] = segment
	}
	return result
}
