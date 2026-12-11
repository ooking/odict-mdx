package main

import (
	_ "embed"
	"strings"
)

//go:embed roots.sql
var rootsSQL string

type wordRoot struct {
	Root     string
	Meaning  string
	Examples []string
}

func writeRoots(b *strings.Builder, roots []wordRoot) {
	if len(roots) == 0 {
		return
	}
	b.WriteString(`<section class="odict-section odict-roots"><h2 class="odict-label">词根</h2><ul class="odict-root-list">`)
	for _, r := range roots {
		b.WriteString(`<li><strong class="odict-root">` + escapedLines(r.Root) + `</strong> · ` + escapedLines(r.Meaning))
		if len(r.Examples) > 0 {
			b.WriteString(`<div class="odict-root-examples">例词：`)
			for i, example := range r.Examples {
				if i > 0 {
					b.WriteString("、")
				}
				b.WriteString(`<span class="odict-root-example">` + escapedLines(example) + `</span>`)
			}
			b.WriteString("</div>")
		}
		b.WriteString("</li>")
	}
	b.WriteString("</ul></section>")
}
