package maintenance

import (
	"html"
	"net/url"
	"regexp"
	"strings"

	htmlnode "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const MaxNoticeBytes = 20000

var noticeColor = regexp.MustCompile(`^#[0-9a-fA-F]{3}(?:[0-9a-fA-F]{3})?$`)

// SanitizeNotice keeps the small set of formatting used by the
// source notice. Links are always external and scripts or embedded content are dropped.
func SanitizeNotice(input string) string {
	context := &htmlnode.Node{Type: htmlnode.ElementNode, Data: "div", DataAtom: atom.Div}
	nodes, err := htmlnode.ParseFragment(strings.NewReader(input), context)
	if err != nil {
		return ""
	}
	var result strings.Builder
	for _, node := range nodes {
		writeNoticeNode(&result, node)
	}
	return result.String()
}

func writeNoticeNode(out *strings.Builder, node *htmlnode.Node) {
	switch node.Type {
	case htmlnode.TextNode:
		out.WriteString(html.EscapeString(node.Data))
	case htmlnode.ElementNode:
		tag := strings.ToLower(node.Data)
		switch tag {
		case "script", "style", "iframe", "svg", "math", "object", "form", "input":
			return
		case "br":
			out.WriteString("<br>")
			return
		case "p", "div", "strong", "b", "em", "i", "u", "ul", "ol", "li", "span", "font", "a":
			if tag == "a" {
				href := ""
				for _, attribute := range node.Attr {
					if strings.EqualFold(attribute.Key, "href") {
						href = strings.TrimSpace(attribute.Val)
						break
					}
				}
				parsed, err := url.Parse(href)
				if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
					for child := node.FirstChild; child != nil; child = child.NextSibling {
						writeNoticeNode(out, child)
					}
					return
				}
				out.WriteString(`<a href="` + html.EscapeString(href) + `" target="_blank" rel="noopener noreferrer">`)
			} else if tag == "span" || tag == "font" {
				color := ""
				for _, attribute := range node.Attr {
					if tag == "font" && strings.EqualFold(attribute.Key, "color") && noticeColor.MatchString(strings.TrimSpace(attribute.Val)) {
						color = strings.TrimSpace(attribute.Val)
						continue
					}
					if strings.EqualFold(attribute.Key, "style") {
						for _, property := range strings.Split(attribute.Val, ";") {
							parts := strings.SplitN(property, ":", 2)
							if len(parts) == 2 && strings.EqualFold(strings.TrimSpace(parts[0]), "color") {
								candidate := strings.TrimSpace(parts[1])
								if noticeColor.MatchString(candidate) {
									color = candidate
								}
							}
						}
					}
				}
				if color != "" {
					out.WriteString(`<span style="color:` + color + `">`)
				} else {
					out.WriteString("<span>")
				}
			} else {
				out.WriteString("<" + tag + ">")
			}
			for child := node.FirstChild; child != nil; child = child.NextSibling {
				writeNoticeNode(out, child)
			}
			if tag == "font" {
				out.WriteString("</span>")
			} else {
				out.WriteString("</" + tag + ">")
			}
		default:
			for child := node.FirstChild; child != nil; child = child.NextSibling {
				writeNoticeNode(out, child)
			}
		}
	}
}
