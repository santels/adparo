package pdf

import "regexp"

var textParts = regexp.MustCompile(`\n|[ \t\r]+|[^ \t\r\n]+`)

func (d document) wrap(spans []span, width, size float64) [][]span {
	lines := [][]span{}
	line, word := []span{}, []span{}
	var lineWidth, wordWidth, spaceWidth float64
	var space span

	nextLine := func() {
		lines = append(lines, line)
		line, lineWidth = []span{}, 0
	}
	appendSpan := func(run span, width float64) {
		line = append(line, run)
		lineWidth += width
	}
	flushWord := func() {
		if len(word) == 0 {
			return
		}
		if len(line) > 0 {
			if lineWidth+spaceWidth+wordWidth > width {
				nextLine()
			} else if spaceWidth > 0 {
				appendSpan(space, spaceWidth)
			}
		}
		if wordWidth <= width {
			line = append(line, word...)
			lineWidth += wordWidth
		} else {
			for _, run := range word {
				d.setFont(run, size)
				for _, char := range run.text {
					run.text = string(char)
					charWidth := d.pdf.GetStringWidth(run.text)
					if len(line) > 0 && lineWidth+charWidth > width {
						nextLine()
					}
					appendSpan(run, charWidth)
				}
			}
		}
		word, wordWidth, spaceWidth = word[:0], 0, 0
	}

	for _, run := range spans {
		for _, part := range textParts.FindAllString(run.text, -1) {
			switch part[0] {
			case '\n':
				flushWord()
				nextLine()
				spaceWidth = 0
			case ' ', '\t', '\r':
				flushWord()
				space = run
				space.text = " "
				d.setFont(space, size)
				spaceWidth = d.pdf.GetStringWidth(space.text)
			default:
				run.text = part
				word = append(word, run)
				d.setFont(run, size)
				wordWidth += d.pdf.GetStringWidth(part)
			}
		}
	}
	flushWord()
	return append(lines, line)
}
