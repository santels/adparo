package pdf

import (
	"strings"

	"codeberg.org/go-pdf/fpdf"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/goregular"
)

const (
	margin       = 17.0
	bodySize     = 10.5
	bodyHeight   = 5.0
	bulletIndent = 5.0
)

type span struct {
	text   string
	link   string
	bold   bool
	italic bool
}

type document struct {
	pdf    *fpdf.Fpdf
	right  float64
	bottom float64
}

func newDocument() document {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(margin, margin, margin)
	pdf.SetCellMargin(0)
	pdf.SetAutoPageBreak(false, margin)
	pdf.SetDrawColor(145, 145, 145)
	pdf.AddUTF8FontFromBytes("Go", "", goregular.TTF)
	pdf.AddUTF8FontFromBytes("Go", "B", gobold.TTF)
	pdf.AddUTF8FontFromBytes("Go", "I", goitalic.TTF)
	pdf.AddUTF8FontFromBytes("Go", "BI", gobolditalic.TTF)
	pdf.AddPage()
	width, height := pdf.GetPageSize()
	return document{pdf: pdf, right: width - margin, bottom: height - margin}
}

func (d document) paragraph(spans []span, indent float64, bullet bool) {
	mark := ""
	gap := 2.0
	if indent > 0 {
		gap = 0.7
	}
	if bullet {
		mark = "•"
	}
	d.lines(spans, mark, lineStyle{
		x: margin + indent, size: bodySize, height: bodyHeight, after: gap,
	})
}

func (d document) heading(spans []span, indent float64, level int, hasNext bool) {
	style := lineStyle{x: margin + indent, before: 2, after: 1, size: 11, height: 5.5}
	switch level {
	case 1:
		style.size, style.height, style.before = 22, 10, 0
	case 2:
		style.size, style.height, style.before = 13, 6.5, 3
	}
	if hasNext {
		style.keepWithNext = style.after + 3 + 2*bodyHeight
	}
	for i := range spans {
		spans[i].bold = true
	}
	d.lines(spans, "", style)
}

func (d document) divider(indent float64) {
	const height = 4.0
	d.ensurePageSpace(height)
	y := d.pdf.GetY()
	d.pdf.Line(margin+indent, y+height/2, d.right, y+height/2)
	d.pdf.SetY(y + height)
}

type lineStyle struct {
	x            float64
	size         float64
	height       float64
	before       float64
	after        float64
	keepWithNext float64
}

func (d document) lines(spans []span, bullet string, style lineStyle) {
	lines := d.wrap(spans, max(1, d.right-style.x), style.size)
	d.pdf.Ln(style.before)
	for i, line := range lines {
		d.ensurePageSpace(style.requiredPageSpace(i, len(lines)))
		y := d.pdf.GetY()
		if i == 0 && bullet != "" {
			d.pdf.SetXY(style.x-bulletIndent, y)
			d.draw(span{text: bullet}, style)
		}
		d.pdf.SetXY(style.x, y)
		d.drawLine(line, style)
		d.pdf.SetY(y + style.height)
	}
	d.pdf.Ln(style.after)
}

func (style lineStyle) requiredPageSpace(index, count int) float64 {
	switch {
	case index == 0 && count <= 3:
		return style.height*float64(count) + style.keepWithNext
	case index == count-1:
		return style.height + style.keepWithNext
	case index == 0 || index == count-2:
		return 2 * style.height
	default:
		return style.height
	}
}

func (d document) ensurePageSpace(height float64) {
	if d.pdf.GetY()+height > d.bottom {
		d.pdf.AddPage()
	}
}

func (d document) drawLine(line []span, style lineStyle) {
	for len(line) > 0 {
		run := line[0]
		var text strings.Builder
		text.WriteString(run.text)
		line = line[1:]
		for len(line) > 0 && sameStyle(run, line[0]) {
			text.WriteString(line[0].text)
			line = line[1:]
		}
		run.text = text.String()
		d.draw(run, style)
	}
}

func sameStyle(a, b span) bool {
	return a.bold == b.bold && a.italic == b.italic && a.link == b.link
}

func (d document) draw(run span, style lineStyle) {
	d.setFont(run, style.size)
	width := d.pdf.GetStringWidth(run.text)
	if run.link != "" {
		d.pdf.SetTextColor(28, 78, 136)
	}
	d.pdf.CellFormat(
		width, style.height, run.text, "", 0, "", false, 0, run.link,
	)
	if run.link != "" {
		d.pdf.SetTextColor(0, 0, 0)
	}
}

func (d document) setFont(run span, size float64) {
	style := ""
	if run.bold {
		style += "B"
	}
	if run.italic {
		style += "I"
	}
	d.pdf.SetFont("Go", style, size)
}
