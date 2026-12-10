package subscription

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/mmcdole/gofeed"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"net/http"
	"net/url"
	"time"
)

// validateURL 校验外部源地址为带主机且未嵌入凭据的 HTTP 或 HTTPS URL。
func validateURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("parse URL: %w", err)
	}
	if (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil {
		return fmt.Errorf("RSS URL must be HTTP or HTTPS without embedded credentials")
	}
	return nil
}

// fetch 使用当前代理与请求预算抓取订阅源，解析后保留响应关闭错误。
func fetch(ctx context.Context, raw string, settings Settings) (feed *gofeed.Feed, err error) {
	if err := validateURL(raw); err != nil {
		return nil, err
	}
	client, err := settings.client()
	if err != nil {
		return nil, err
	}
	defer client.CloseIdleConnections()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", settings.UserAgent)
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("fetch RSS: %w", err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("RSS origin returned HTTP %d", response.StatusCode)
	}
	parsed, err := gofeed.NewParser().Parse(response.Body)
	if err != nil {
		return nil, fmt.Errorf("parse RSS: %w", err)
	}
	return parsed, nil
}

// saveEntries 按源条目的反向顺序保存去重记录，并解析相对链接和媒体地址。
func saveEntries(tx *gorm.DB, sourceID uint, sourceURL string, items []*gofeed.Item) error {
	// 以源内顺序的反向插入建立递增游标，使常见的倒序 RSS 按时间顺序投递。
	for index := len(items) - 1; index >= 0; index-- {
		original := items[index]
		copy := *original
		item := &copy
		base, err := url.Parse(sourceURL)
		if err != nil {
			return err
		}
		link, err := url.Parse(item.Link)
		if err != nil {
			return fmt.Errorf("parse entry link: %w", err)
		}
		if item.Link != "" {
			item.Link = base.ResolveReference(link).String()
		}
		body := item.Content
		if body == "" {
			body = item.Description
		}
		identity := item.GUID
		if identity == "" {
			identity = item.Link
		}
		if identity == "" {
			encoded, err := json.Marshal([]string{item.Title, item.Published, body})
			if err != nil {
				return err
			}
			identity = string(encoded)
		}
		mediaItem := *item
		if mediaItem.Link == "" {
			mediaItem.Link = sourceURL
		}
		media, err := json.Marshal(ExtractMedia(&mediaItem))
		if err != nil {
			return err
		}
		published := time.Time{}
		if item.PublishedParsed != nil {
			published = *item.PublishedParsed
		}
		entry := Entry{SourceID: sourceID, Identity: identity, Title: item.Title, Link: item.Link, Body: body, MediaJSON: string(media), PublishedAt: published}
		if err = tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&entry).Error; err != nil {
			return fmt.Errorf("save RSS entry: %w", err)
		}
	}
	return nil
}
