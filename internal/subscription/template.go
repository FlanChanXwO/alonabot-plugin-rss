package subscription

import (
	"bytes"
	"fmt"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"golang.org/x/net/html"
	htmlstd "html"
	"strings"
	"text/template"
	"unicode/utf16"
)

const defaultHTMLTemplate = "<b>{{.SourceTitle}}</b>\n<a href=\"{{.RawLink}}\">{{.ContentTitle}}</a>{{if .PreviewText}}\n{{.PreviewText}}{{end}}{{if .EnableTelegraph}}\n{{.TelegraphURL}}{{end}}{{if .Tags}}\n{{.Tags}}{{end}}"
const defaultMarkdownTemplate = "**{{.SourceTitle}}**\n[{{.ContentTitle}}]({{.RawLink}}){{if .PreviewText}}\n{{.PreviewText}}{{end}}{{if .EnableTelegraph}}\n{{.TelegraphURL}}{{end}}{{if .Tags}}\n{{.Tags}}{{end}}"
const maxCaptionUnits = 1024 // Telegram caption 使用 UTF-16 码元。

// parseTemplate 按消息格式选择默认模板，解析自定义模板并报告缺失字段错误。
func parseTemplate(s Settings) (*template.Template, error) {
	text := s.Template
	if text == "" {
		text = defaultHTMLTemplate
		if s.Format == "markdown" {
			text = defaultMarkdownTemplate
		}
	}
	parsed, err := template.New("rss").Option("missingkey=error").Parse(text)
	if err != nil {
		return nil, fmt.Errorf("parse message template: %w", err)
	}
	return parsed, nil
}

// plainHTML 提取 HTML 正文与段落换行，跳过 script 和 style 内容。
func plainHTML(body string) string {
	document, err := html.Parse(strings.NewReader(body))
	if err != nil {
		return body
	}
	var text strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && (n.Data == "script" || n.Data == "style") {
			return
		}
		if n.Type == html.TextNode {
			text.WriteString(n.Data)
		}
		if n.Type == html.ElementNode && (n.Data == "br" || n.Data == "p" || n.Data == "div") {
			text.WriteByte('\n')
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
		if n.Type == html.ElementNode && (n.Data == "p" || n.Data == "div") {
			text.WriteByte('\n')
		}
	}
	walk(document)
	return strings.TrimSpace(text.String())
}

// render 按当前模板和订阅设置渲染正文及媒体说明，并转义插入的文本。
func render(entry Entry, source Source, sub Subscription, settings Settings, telegraph string) (message.Segment, string, error) {
	preview := []rune(plainHTML(entry.Body))
	if len(preview) > settings.PreviewCharacters {
		preview = preview[:settings.PreviewCharacters]
	}
	values := map[string]any{"SourceTitle": source.Title, "ContentTitle": entry.Title, "RawLink": entry.Link, "PreviewText": string(preview), "Tags": sub.Tags, "TelegraphURL": telegraph, "EnableTelegraph": sub.Telegraph && telegraph != ""}
	for key, value := range values {
		text, ok := value.(string)
		if !ok {
			continue
		}
		if settings.Format == "html" {
			values[key] = htmlstd.EscapeString(text)
		} else {
			values[key] = escapeMarkdown(text)
		}
	}
	parsed, err := parseTemplate(settings)
	if err != nil {
		return nil, "", err
	}
	var output bytes.Buffer
	if err = parsed.Execute(&output, values); err != nil {
		return nil, "", fmt.Errorf("render message template: %w", err)
	}
	if settings.Format == "markdown" {
		segment := message.Markdown(output.String())
		return segment, captionLinks(segment.PlainText().Text, entry.Link, telegraph), nil
	}
	rich, err := richHTML(output.String())
	return rich, captionLinks(rich.Text, entry.Link, telegraph), err
}

// captionLinks 为纯文本 caption 保留富文本链接的实际地址。
func captionLinks(text string, links ...string) string {
	for _, link := range links {
		if link != "" && !strings.Contains(text, link) {
			text += "\n" + link
		}
	}
	return text
}

// escapeMarkdown 转义模板插值中 Markdown 的特殊字符。
func escapeMarkdown(s string) string {
	return strings.NewReplacer("\\", "\\\\", "*", "\\*", "_", "\\_", "[", "\\[", "]", "\\]", "(", "\\(", ")", "\\)", "`", "\\`").Replace(s)
}

// richHTML 将 HTML 转为文本和 UTF-16 偏移的消息实体。
func richHTML(body string) (message.TextSegment, error) {
	document, err := html.Parse(strings.NewReader(body))
	if err != nil {
		return message.TextSegment{}, err
	}
	var text strings.Builder
	var entities []message.TextEntity
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			text.WriteString(n.Data)
			return
		}
		start := uint32(len(utf16.Encode([]rune(text.String()))))
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
		end := uint32(len(utf16.Encode([]rune(text.String()))))
		entity := message.TextEntity{OffsetUTF16: start, LengthUTF16: end - start}
		switch n.Data {
		case "b", "strong":
			entity.Type = message.EntityBold
		case "i", "em":
			entity.Type = message.EntityItalic
		case "u":
			entity.Type = message.EntityUnderline
		case "s", "del":
			entity.Type = message.EntityStrikethrough
		case "code":
			entity.Type = message.EntityCode
		case "pre":
			entity.Type = message.EntityPre
		case "a":
			entity.Type = message.EntityTextLink
			entity.URL = attribute(n, "href")
		case "br":
			text.WriteByte('\n')
		case "p", "div":
			text.WriteByte('\n')
		}
		if entity.Type != 0 && entity.LengthUTF16 > 0 && (entity.Type != message.EntityTextLink || entity.URL != "") {
			entities = append(entities, entity)
		}
	}
	walk(document)
	return message.TextSegment{Text: text.String(), Entities: entities}, nil
}
