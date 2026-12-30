package subscription

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/AlonaBot/AlonaBot/sdk/kv"
	"golang.org/x/net/html"
	"net/http"
	"net/url"
	"strings"
)

const telegraphEndpoint = "https://api.telegra.ph/"
const telegraphTokenKey = "rss.telegraph.token"

// telegraphCall 调用 Telegraph 表单接口，解码业务结果并保留请求与关闭错误。
func telegraphCall(ctx context.Context, settings Settings, method string, values url.Values, result any) (err error) {
	client, err := settings.client()
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, telegraphEndpoint+method, strings.NewReader(values.Encode()))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("call Telegraph %s: %w", method, err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("telegraph returned HTTP %d", response.StatusCode)
	}
	var envelope struct {
		OK     bool            `json:"ok"`
		Result json.RawMessage `json:"result"`
		Error  string          `json:"error"`
	}
	if err = json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		return fmt.Errorf("decode Telegraph: %w", err)
	}
	if !envelope.OK {
		return fmt.Errorf("telegraph %s failed: %s", method, envelope.Error)
	}
	if err = json.Unmarshal(envelope.Result, result); err != nil {
		return fmt.Errorf("decode Telegraph result: %w", err)
	}
	return nil
}

// telegraphToken 优先读取配置或受管令牌，确需建号时创建账号并持久化令牌。
func telegraphToken(ctx context.Context, s Settings) (string, error) {
	if s.TelegraphToken != "" {
		return s.TelegraphToken, nil
	}
	token, ok, err := kv.Get(ctx, telegraphTokenKey)
	if err != nil {
		return "", err
	}
	if ok {
		return string(token), nil
	}
	if s.TelegraphAccount == "" {
		s.TelegraphAccount = defaultTelegraphName
	}
	var account struct {
		Token string `json:"access_token"`
	}
	if err = telegraphCall(ctx, s, "createAccount", url.Values{"short_name": {s.TelegraphAccount}, "author_name": {s.AuthorName}, "author_url": {s.AuthorURL}}, &account); err != nil {
		return "", err
	}
	if account.Token == "" {
		return "", fmt.Errorf("telegraph account returned an empty token")
	}
	if err = kv.Set(ctx, telegraphTokenKey, []byte(account.Token)); err != nil {
		return "", err
	}
	return account.Token, nil
}

type telegraphNode struct {
	Tag      string            `json:"tag"`
	Attrs    map[string]string `json:"attrs,omitempty"`
	Children []any             `json:"children,omitempty"`
}

// telegraphContent 将源 HTML 转为 Telegraph 支持的节点，并保留原文链接。
func telegraphContent(body, link string) ([]byte, error) {
	document, err := html.Parse(strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	allowed := map[string]bool{"a": true, "b": true, "blockquote": true, "br": true, "code": true, "em": true, "h3": true, "h4": true, "hr": true, "i": true, "iframe": true, "img": true, "li": true, "ol": true, "p": true, "pre": true, "s": true, "strong": true, "u": true, "ul": true, "video": true}
	base, err := url.Parse(link)
	if err != nil {
		return nil, err
	}
	var convert func(*html.Node) []any
	convert = func(node *html.Node) []any {
		if node.Type == html.TextNode {
			return []any{node.Data}
		}
		if node.Data == "script" || node.Data == "style" {
			return nil
		}
		var children []any
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			children = append(children, convert(child)...)
		}
		if !allowed[node.Data] {
			return children
		}
		attrs := make(map[string]string)
		for _, key := range []string{"href", "src"} {
			raw := attribute(node, key)
			if raw == "" {
				continue
			}
			parsed, e := url.Parse(raw)
			if e == nil {
				parsed = base.ResolveReference(parsed)
				if parsed.Scheme == "https" || parsed.Scheme == "http" {
					attrs[key] = parsed.String()
				}
			}
		}
		return []any{telegraphNode{Tag: node.Data, Attrs: attrs, Children: children}}
	}
	nodes := convert(document)
	if link != "" {
		nodes = append(nodes, telegraphNode{Tag: "p", Children: []any{telegraphNode{Tag: "a", Attrs: map[string]string{"href": link}, Children: []any{link}}}})
	}
	return json.Marshal(nodes)
}

// publish 取得账号令牌后发布条目阅读页，返回页面地址或原始错误。
func publish(ctx context.Context, s Settings, entry Entry) (string, error) {
	token, err := telegraphToken(ctx, s)
	if err != nil {
		return "", err
	}
	content, err := telegraphContent(entry.Body, entry.Link)
	if err != nil {
		return "", err
	}
	var page struct {
		URL string `json:"url"`
	}
	err = telegraphCall(ctx, s, "createPage", url.Values{"access_token": {token}, "title": {entry.Title}, "content": {string(content)}, "author_name": {s.AuthorName}, "author_url": {s.AuthorURL}, "return_content": {"false"}}, &page)
	return page.URL, err
}
