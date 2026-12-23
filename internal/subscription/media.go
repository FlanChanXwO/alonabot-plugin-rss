package subscription

import (
	"net/url"
	"path"
	"strings"

	"github.com/mmcdole/gofeed"
	extensions "github.com/mmcdole/gofeed/extensions"
	"golang.org/x/net/html"
)

const maxEntryMedia = 40 // 沿用 flowerss 每条目最多四十个媒体地址的行为。
const maxAlbumMedia = 10 // Telegram 相册最多十项。
const (
	mediaImage     = "image"
	mediaVideo     = "video"
	mediaAnimation = "animation"
	mediaAudio     = "audio"
)

// Media 保存源中的原始媒体地址与展示类型。
type Media struct {
	URL    string
	Type   string
	Poster string `json:",omitempty"`
	Probe  bool   `json:",omitempty"`
	Cover  bool   `json:",omitempty"` // 代替无法发送的视频，说明中注明。
}

// mediaType 根据 MIME、扩展名和 GIF 参数判定媒体类别，未知时保留调用方类别。
func mediaType(raw, mime, fallback string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return fallback
	}
	extension := strings.ToLower(path.Ext(parsed.Path))
	mime = strings.ToLower(strings.Split(mime, ";")[0])
	switch {
	case mime == "image/gif" || extension == ".gif" || parsed.Query().Get("format") == "gif":
		return mediaAnimation
	case strings.HasPrefix(mime, "video/") || extension == ".mp4" || extension == ".webm" || extension == ".m4v":
		return mediaVideo
	case strings.HasPrefix(mime, "audio/") || extension == ".mp3" || extension == ".m4a" || extension == ".ogg":
		return mediaAudio
	case strings.HasPrefix(mime, "image/") || extension == ".jpg" || extension == ".jpeg" || extension == ".png" || extension == ".webp":
		return mediaImage
	default:
		return fallback
	}
}

// attribute 读取节点中首个同名属性，缺少时返回空串。
func attribute(node *html.Node, name string) string {
	for _, a := range node.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

// mediaURL 依次读取原始媒体地址属性，再选取 srcset 的末项地址。
func mediaURL(node *html.Node) string {
	for _, key := range []string{"src", "data-src", "data-original"} {
		if value := attribute(node, key); value != "" {
			return value
		}
	}
	sets := strings.Split(attribute(node, "srcset"), ",")
	if len(sets) > 0 {
		fields := strings.Fields(sets[len(sets)-1])
		if len(fields) > 0 {
			return fields[0]
		}
	}
	return ""
}

// ExtractMedia 提取 HTML 与 enclosure 中的媒体，保留原始顺序并去重。
func ExtractMedia(item *gofeed.Item) []Media {
	result := make([]Media, 0)
	seen := make(map[string]bool)
	base, _ := url.Parse(item.Link)
	resolve := func(raw string) string {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return ""
		}
		parsed, err := url.Parse(raw)
		if err != nil {
			return ""
		}
		if base != nil {
			parsed = base.ResolveReference(parsed)
		}
		if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil {
			return ""
		}
		parsed.Fragment = ""
		return parsed.String()
	}
	add := func(raw, mime, fallback, poster string) {
		raw = resolve(raw)
		if len(result) >= maxEntryMedia || raw == "" || seen[raw] {
			return
		}
		typ := mediaType(raw, mime, "")
		// img 只能说明是图片，无法区分静态图和 GIF。
		probe := typ == "" && (fallback == mediaImage || fallback == "")
		if typ == "" {
			typ = fallback
		}
		seen[raw] = true
		result = append(result, Media{URL: raw, Type: typ, Poster: resolve(poster), Probe: probe})
	}
	for _, body := range []string{item.Content, item.Description} {
		document, err := html.Parse(strings.NewReader(body))
		if err != nil {
			continue
		}
		var walk func(*html.Node, string)
		walk = func(node *html.Node, parent string) {
			next := parent
			if node.Type == html.ElementNode {
				switch node.Data {
				case "video":
					next = mediaVideo
					add(mediaURL(node), attribute(node, "type"), next, attribute(node, "poster"))
				case "audio":
					next = mediaAudio
					add(mediaURL(node), attribute(node, "type"), next, "")
				case "source":
					add(mediaURL(node), attribute(node, "type"), parent, attribute(node.Parent, "poster"))
				case "img":
					if parent != mediaVideo && parent != mediaAudio {
						add(mediaURL(node), attribute(node, "type"), mediaImage, "")
					}
				}
			}
			for child := node.FirstChild; child != nil; child = child.NextSibling {
				walk(child, next)
			}
		}
		walk(document, "")
	}
	var thumbnails []string
	var visitExtensions func(map[string][]extensions.Extension)
	visitExtensions = func(groups map[string][]extensions.Extension) {
		for _, group := range groups {
			for _, extension := range group {
				if strings.EqualFold(extension.Name, "thumbnail") {
					thumbnails = append(thumbnails, extension.Attrs["url"])
				} else {
					fallback := ""
					switch extension.Attrs["medium"] {
					case "image":
						fallback = mediaImage
					case "video":
						fallback = mediaVideo
					case "audio":
						fallback = mediaAudio
					}
					// 扩展中还包含作者主页等普通链接，只有媒体节点可在类型缺失时探测。
					if fallback != "" || strings.EqualFold(extension.Name, "content") || mediaType(extension.Attrs["url"], extension.Attrs["type"], "") != "" {
						add(extension.Attrs["url"], extension.Attrs["type"], fallback, "")
					}
				}
				visitExtensions(extension.Children)
			}
		}
	}
	for _, namespace := range item.Extensions {
		visitExtensions(namespace)
	}
	for _, enclosure := range item.Enclosures {
		add(enclosure.URL, enclosure.Type, "", "")
	}
	if len(result) == 0 {
		for _, thumbnail := range thumbnails {
			add(thumbnail, "", mediaImage, "")
		}
	}
	if len(result) == 0 && item.Image != nil {
		add(item.Image.URL, "", mediaImage, "")
	}
	return result
}
