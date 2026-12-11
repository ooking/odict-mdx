package main

import (
	"html"
	"strings"
)

type entry struct {
	roots                       []wordRoot
	word, phonetic, translation string
	tags                        []string
}

func escapedLines(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	return strings.ReplaceAll(html.EscapeString(text), "\n", "<br> ")
}

func (e entry) body() string {
	var b strings.Builder
	b.WriteString(`<link rel="stylesheet" type="text/css" href="ODict.css"><article class="odict-entry"><h1 class="odict-headword">`)
	b.WriteString(html.EscapeString(e.word))
	b.WriteString("</h1>")
	writeTextSection(&b, "odict-phonetic", "音标", "", e.phonetic)
	writeTextSection(&b, "odict-translation", "中文释义", ` data-odict-summary="" lang="zh-CN"`, e.translation)
	writeRoots(&b, e.roots)
	writeTags(&b, e.tags)
	b.WriteString("</article>")
	return b.String()
}

func writeTextSection(b *strings.Builder, class, label, attributes, value string) {
	if value == "" {
		return
	}
	b.WriteString(`<section class="odict-section ` + class + `"><h2 class="odict-label">` + label + `</h2><p class="odict-value"` + attributes + `>` + escapedLines(value) + `</p></section>`)
}

func writeTags(b *strings.Builder, tags []string) {
	if len(tags) == 0 {
		return
	}
	b.WriteString(`<section class="odict-section odict-tags odict-meta"><h2 class="odict-label">适用考试</h2><p class="odict-value">`)
	for i, tag := range tags {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(`<span class="odict-tag">` + escapedLines(tag) + `</span>`)
	}
	b.WriteString("</p></section>")
}
