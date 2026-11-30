package pdf

import (
	"bytes"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

func Render(markdown []byte) ([]byte, error) {
	if !utf8.Valid(markdown) {
		return nil, fmt.Errorf("Markdown must be valid UTF-8")
	}
	parser := goldmark.New(goldmark.WithExtensions(
		extension.Table, extension.Strikethrough, extension.TaskList,
	)).Parser()
	root := parser.Parse(text.NewReader(markdown))
	renderer := newDocument()
	if err := renderer.blocks(root, markdown, 0, false); err != nil {
		return nil, err
	}
	var output bytes.Buffer
	if err := renderer.pdf.Output(&output); err != nil {
		return nil, fmt.Errorf("encode PDF: %w", err)
	}
	return output.Bytes(), nil
}

func (d document) blocks(parent ast.Node, source []byte, indent float64, bullet bool) error {
	for node := parent.FirstChild(); node != nil; node = node.NextSibling() {
		if bullet && node.Kind() != ast.KindParagraph && node.Kind() != ast.KindTextBlock {
			d.paragraph(nil, indent, true)
			bullet = false
		}
		switch n := node.(type) {
		case *ast.Paragraph, *ast.TextBlock, *ast.Heading:
			spans, err := blockSpans(node, source)
			if err != nil {
				return err
			}
			if heading, ok := n.(*ast.Heading); ok {
				d.heading(spans, indent, heading.Level, node.NextSibling() != nil)
			} else {
				d.paragraph(spans, indent, bullet)
				bullet = false
			}
		case *ast.ThematicBreak:
			d.divider(indent)
		case *ast.List:
			if n.IsOrdered() {
				return fmt.Errorf("unsupported Markdown in PDF: ordered list")
			}
			if margin+indent+bulletIndent >= d.right {
				return fmt.Errorf("bullet list is nested too deeply for the PDF page")
			}
			for item := n.FirstChild(); item != nil; item = item.NextSibling() {
				if err := d.blocks(item, source, indent+bulletIndent, true); err != nil {
					return err
				}
			}
			d.pdf.Ln(1)
		default:
			return unsupported(node)
		}
	}
	if bullet {
		d.paragraph(nil, indent, true)
	}
	return nil
}

func blockSpans(node ast.Node, source []byte) ([]span, error) {
	spans, err := inlineSpans(node, source, span{}, nil)
	if err != nil {
		return nil, err
	}
	const firstUnsupportedCharacter = '\uffff'
	for _, run := range spans {
		for _, char := range run.text {
			if char >= firstUnsupportedCharacter {
				return nil, fmt.Errorf("unsupported PDF character %U", char)
			}
		}
	}
	return spans, nil
}

func inlineSpans(parent ast.Node, source []byte, style span, spans []span) ([]span, error) {
	for node := parent.FirstChild(); node != nil; node = node.NextSibling() {
		run := style
		var lineBreak, descend bool
		switch n := node.(type) {
		case *ast.Text:
			run.text = markdownText(n.Value(source), n.IsRaw())
			lineBreak = n.SoftLineBreak() || n.HardLineBreak()
		case *ast.String:
			run.text = markdownText(n.Value, n.IsRaw() || n.IsCode())
		case *ast.Emphasis:
			run.bold = run.bold || n.Level == 2
			run.italic = run.italic || n.Level != 2
			descend = true
		case *ast.Link:
			target, err := linkTarget(util.URLEscape(n.Destination, true))
			if err != nil {
				return nil, err
			}
			run.link, descend = target, true
		case *ast.AutoLink:
			destination := n.URL(source)
			if n.AutoLinkType == ast.AutoLinkEmail && !bytes.HasPrefix(bytes.ToLower(destination), []byte("mailto:")) {
				destination = append([]byte("mailto:"), destination...)
			}
			target, err := linkTarget(util.URLEscape(destination, false))
			if err != nil {
				return nil, err
			}
			run.link = target
			run.text = string(n.Label(source))
		default:
			return nil, unsupported(node)
		}
		if descend {
			var err error
			spans, err = inlineSpans(node, source, run, spans)
			if err != nil {
				return nil, err
			}
			continue
		}
		spans = append(spans, run)
		if lineBreak {
			spans = append(spans, span{text: "\n"})
		}
	}
	return spans, nil
}

func markdownText(value []byte, literal bool) string {
	if literal {
		return string(value)
	}
	return string(util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(value))))
}

func unsupported(node ast.Node) error {
	return fmt.Errorf("unsupported Markdown in PDF: %s", node.Kind())
}

var webDomain = regexp.MustCompile(`(?i)^(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.)+[a-z](?:[a-z0-9-]*[a-z0-9])?\.?$`)

func linkTarget(destination []byte) (string, error) {
	target := string(destination)
	parsed, err := url.Parse(target)
	if err == nil {
		switch strings.ToLower(parsed.Scheme) {
		case "http", "https":
			if parsed.Hostname() != "" {
				return target, nil
			}
		case "mailto":
			if parsed.Opaque != "" {
				return target, nil
			}
		}
	}
	if withScheme, err := url.Parse("https://" + target); err == nil {
		if withScheme.User == nil && webDomain.MatchString(withScheme.Hostname()) {
			return "https://" + target, nil
		}
	}
	return "", fmt.Errorf("unsupported PDF link target %q: use a web address or mailto link", target)
}
