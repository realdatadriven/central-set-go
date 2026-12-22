package main

import (
	"html"
	"net/http"
	"net/url"
	"strings"

	htmlnode "golang.org/x/net/html"
)

var contactMessageTags = map[string]bool{
	"a": true, "b": true, "blockquote": true, "br": true, "code": true,
	"em": true, "h1": true, "h2": true, "h3": true, "i": true, "li": true,
	"ol": true, "p": true, "pre": true, "s": true, "span": true, "strong": true,
	"u": true, "ul": true,
}

var contactMessageBlockTags = map[string]bool{
	"blockquote": true, "h1": true, "h2": true, "h3": true, "li": true,
	"ol": true, "p": true, "pre": true, "ul": true,
}

func sanitizeContactMessage(raw string) (string, string) {
	doc, err := htmlnode.Parse(strings.NewReader(raw))
	if err != nil {
		return "", ""
	}
	var body *htmlnode.Node
	var findBody func(*htmlnode.Node)
	findBody = func(node *htmlnode.Node) {
		if node.Type == htmlnode.ElementNode && node.Data == "body" {
			body = node
			return
		}
		for child := node.FirstChild; child != nil && body == nil; child = child.NextSibling {
			findBody(child)
		}
	}
	findBody(doc)
	if body == nil {
		return "", ""
	}

	var markup, plain strings.Builder
	var render func(*htmlnode.Node)
	render = func(node *htmlnode.Node) {
		switch node.Type {
		case htmlnode.TextNode:
			markup.WriteString(html.EscapeString(node.Data))
			plain.WriteString(node.Data)
			return
		case htmlnode.ElementNode:
			tag := node.Data
			if tag == "script" || tag == "style" || tag == "iframe" || tag == "object" || tag == "svg" || tag == "math" {
				return
			}
			if tag == "br" {
				markup.WriteString("<br>")
				writeContactNewline(&plain)
				return
			}
			if contactMessageBlockTags[tag] {
				writeContactNewline(&plain)
			}
			if contactMessageTags[tag] {
				markup.WriteByte('<')
				markup.WriteString(tag)
				if tag == "a" {
					for _, attr := range node.Attr {
						if attr.Key == "href" && safeContactHref(attr.Val) {
							markup.WriteString(` href="`)
							markup.WriteString(html.EscapeString(attr.Val))
							markup.WriteByte('"')
							break
						}
					}
				}
				markup.WriteByte('>')
			}
			for child := node.FirstChild; child != nil; child = child.NextSibling {
				render(child)
			}
			if contactMessageTags[tag] && tag != "br" {
				markup.WriteString("</")
				markup.WriteString(tag)
				markup.WriteByte('>')
			}
			if contactMessageBlockTags[tag] {
				writeContactNewline(&plain)
			}
		default:
			for child := node.FirstChild; child != nil; child = child.NextSibling {
				render(child)
			}
		}
	}
	for child := body.FirstChild; child != nil; child = child.NextSibling {
		render(child)
	}
	return strings.TrimSpace(markup.String()), strings.TrimSpace(plain.String())
}

func safeContactHref(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	switch strings.ToLower(parsed.Scheme) {
	case "http", "https", "mailto":
		return true
	default:
		return false
	}
}

func writeContactNewline(builder *strings.Builder) {
	if builder.Len() > 0 && !strings.HasSuffix(builder.String(), "\n") {
		builder.WriteByte('\n')
	}
}

func writeContactResult(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	class := "text-error"
	if status < http.StatusBadRequest {
		class = "text-success"
	}
	_, _ = w.Write([]byte(`<p class="` + class + `">` + html.EscapeString(message) + `</p>`))
}
