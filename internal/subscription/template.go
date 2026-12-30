package subscription

import (
	"bytes"
	"fmt"
	htmlstd "html"
	"regexp"
	"slices"
	"strings"
	"text/template"
	"unicode/utf16"

	"github.com/AlonaBot/AlonaBot/contracts/markdown"
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"golang.org/x/net/html"
)

const defaultHTMLTemplate = `<b>{{.SourceTitle}}</b>
<a href="{{.RawLink}}">{{.ContentTitle}}</a>{{if .PreviewText}}
<blockquote expandable>{{.PreviewText}}</blockquote>{{end}}{{if .EnableTelegraph}}
<a href="{{.TelegraphURL}}">{{.ReadMore}}</a>{{end}}{{if .Tags}}
{{.Tags}}{{end}}`
const defaultMarkdownTemplate = `**{{.SourceTitle}}**
{{if .RawLink}}[{{.ContentTitle}}]({{.RawLink}}){{else}}{{.ContentTitle}}{{end}}{{if .PreviewText}}
{{.PreviewText}}{{end}}{{if .EnableTelegraph}}
[{{.ReadMore}}]({{.TelegraphURL}}){{end}}{{if .Tags}}
{{.Tags}}{{end}}`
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

// rendered 保存同一正文供不同平台使用的写法。
type rendered struct {
	Text  message.TextSegment
	HTML  string // Telegram HTML；Markdown 模板为空。
	Plain string // 带完整网址的纯文本。
}

// render 按当前模板和订阅设置渲染正文及媒体说明，并转义插入的文本。
func render(ctx *sdk.TaskContext, entry Entry, source Source, sub Subscription, settings Settings, readingPage bool) (rendered, error) {
	// 同源条目共享阅读页，关闭的订阅也要对自定义模板隐藏地址。
	if !sub.PublishesTelegraph() {
		entry.TelegraphURL = ""
	}
	title, body := splitTitle(entry.Title, plainHTML(entry.Body), settings.PreviewCharacters)
	preview := []rune(body)
	if len(preview) > settings.PreviewCharacters {
		preview = preview[:settings.PreviewCharacters]
	}
	values := map[string]any{"SourceTitle": source.Title, "ContentTitle": title, "RawLink": entry.Link, "PreviewText": string(preview), "Tags": sub.Tags, "TelegraphURL": entry.TelegraphURL, "EnableTelegraph": entry.TelegraphURL != ""}
	if settings.Template == "" {
		values["ReadMore"] = ctx.T("read_more")
		if readingPage && entry.TelegraphURL != "" && title != "" {
			values["RawLink"] = entry.TelegraphURL
			values["EnableTelegraph"] = false
		}
	}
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
		return rendered{}, err
	}
	var output bytes.Buffer
	if err = parsed.Execute(&output, values); err != nil {
		return rendered{}, fmt.Errorf("render message template: %w", err)
	}
	var result rendered
	if settings.Format == "markdown" {
		text, err := markdown.RichText(output.String())
		if err != nil {
			return rendered{}, fmt.Errorf("render Markdown: %w", err)
		}
		result.Text.Text = text.Text
		for _, e := range text.Entities {
			result.Text.Entities = append(result.Text.Entities, message.TextEntity{
				Type: message.EntityType(e.Type), OffsetUTF16: e.OffsetUtf16, LengthUTF16: e.LengthUtf16,
				URL: e.GetUrl(), Language: e.GetLanguage(),
			})
		}
		result.Plain = markdown.PlainText(output.String())
	} else {
		result.Text, result.HTML, err = richHTML(output.String())
		if err != nil {
			return rendered{}, err
		}
		result.Plain = result.Text.Text
	}
	result.Plain = captionLinks(result.Plain, entry.Link)
	if sub.PublishesTelegraph() {
		result.Plain = captionLinks(result.Plain, entry.TelegraphURL)
	}
	return result, nil
}

// titleSpacing 是标题与正文之间只影响排版的差异，社交平台常把换行写成空格或冒号。
var titleSpacing = regexp.MustCompile(`[\s\p{Z}:：]+`)

// splitTitle 在标题取自正文开头时改用正文首行，避免标题和预览重复；首行超过 limit 时保留截断的标题。
func splitTitle(title, body string, limit int) (string, string) {
	title = strings.TrimSpace(title)
	whole := strings.TrimSuffix(strings.TrimSuffix(title, "…"), "...")
	first, rest, _ := strings.Cut(body, "\n")
	first = strings.TrimSpace(first)
	lead := titleSpacing.ReplaceAllString(whole, "")
	if first == "" || !strings.HasPrefix(titleSpacing.ReplaceAllString(body, ""), lead) {
		return title, body
	}
	complete := lead != "" && len(lead) >= len(titleSpacing.ReplaceAllString(first, ""))
	truncated := lead == "" || whole != title
	if complete || truncated && len([]rune(first)) <= limit {
		return first, strings.TrimSpace(rest)
	}
	return title, body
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

// richHTML 将模板 HTML 转为标准消息实体，并整理成 Telegram 接受的 HTML。
//
// 两种结果的可见文字相同。引用没有对应的标准实体，只保留在 HTML 中；Telegram 拒绝嵌套引用，只取最外层。
func richHTML(body string) (message.TextSegment, string, error) {
	document, err := html.Parse(strings.NewReader(body))
	if err != nil {
		return message.TextSegment{}, "", err
	}
	var text, markup strings.Builder
	write := func(s string) {
		text.WriteString(s)
		markup.WriteString(htmlstd.EscapeString(s))
	}
	quoted := false
	var entities []message.TextEntity
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			write(n.Data)
			return
		}
		quote := n.Data == "blockquote" && !quoted
		closing := ""
		switch n.Data {
		case "b", "strong", "i", "em", "u", "ins", "s", "strike", "del", "code", "pre", "tg-spoiler":
			markup.WriteString("<" + n.Data + ">")
			closing = "</" + n.Data + ">"
		case "a":
			if href := attribute(n, "href"); href != "" {
				markup.WriteString(htmlLink(href))
				closing = "</a>"
			}
		case "blockquote":
			if quote {
				quoted = true
				closing = "</blockquote>"
				if slices.ContainsFunc(n.Attr, func(a html.Attribute) bool { return a.Key == "expandable" }) {
					markup.WriteString("<blockquote expandable>")
				} else {
					markup.WriteString("<blockquote>")
				}
			}
		}
		start := uint32(len(utf16.Encode([]rune(text.String()))))
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
		end := uint32(len(utf16.Encode([]rune(text.String()))))
		markup.WriteString(closing)
		if quote {
			quoted = false
		}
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
		case "br", "p", "div":
			write("\n")
		}
		if entity.Type != 0 && entity.LengthUTF16 > 0 && (entity.Type != message.EntityTextLink || entity.URL != "") {
			entities = append(entities, entity)
		}
	}
	walk(document)
	return message.TextSegment{Text: text.String(), Entities: entities}, markup.String(), nil
}

// htmlLink 返回链接的开始标签。
func htmlLink(href string) string { return `<a href="` + htmlstd.EscapeString(href) + `">` }
