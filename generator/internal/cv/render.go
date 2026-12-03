package cv

import (
	_ "embed"
	"fmt"
	"regexp"
	"strings"
	"text/template"
	"text/template/parse"
)

//go:embed default.tmpl
var defaultTemplate string

var plainTextReplacer = strings.NewReplacer(
	"\r\n", " ", "\r", " ", "\n", " ",
	`\`, `\\`, "*", `\*`, "_", `\_`, "`", "\\`", "~", `\~`,
	"[", `\[`, "]", `\]`, "<", `\<`, ">", `\>`, "|", `\|`,
)

var (
	blockMarker     = regexp.MustCompile(`^([0-9]{1,9})?([#=+.)-])([#=+-]*)([ \t]|$)`)
	entityReference = regexp.MustCompile(`&(#(?:[0-9]+|[xX][0-9a-fA-F]+)|[a-zA-Z][a-zA-Z0-9]*);`)
)

func plainText(value string) string {
	text := plainTextReplacer.Replace(strings.TrimSpace(value))
	text = entityReference.ReplaceAllString(text, "&amp;${1};")
	text = strings.ReplaceAll(text, " #", ` \#`)
	return blockMarker.ReplaceAllString(text, `${1}\${2}${3}${4}`)
}

func RenderMarkdown(view View) (string, error) {
	return renderMarkdown(view, nil)
}

func RenderMarkdownWithTemplate(view View, source string) (string, error) {
	custom := template.New("custom")
	if _, err := custom.Parse(source); err != nil {
		return "", fmt.Errorf("parse section definitions: %w", err)
	}
	if !parse.IsEmptyTree(custom.Root) {
		return "", fmt.Errorf("template must contain only named section definitions")
	}

	overrides := []*template.Template{}
	for _, section := range custom.Templates() {
		if section == custom {
			continue
		}
		if !sectionNames[section.Name()] {
			return "", fmt.Errorf("unknown template section %q", section.Name())
		}
		if parse.IsEmptyTree(section.Root) {
			return "", fmt.Errorf("template section %q is empty", section.Name())
		}
		if call := findTemplateCall(section.Root); call != nil {
			return "", fmt.Errorf("template section %q cannot call template %q", section.Name(), call.Name)
		}
		overrides = append(overrides, section)
	}
	if len(overrides) == 0 {
		return "", fmt.Errorf("template must define at least one section")
	}

	return renderMarkdown(view, overrides)
}

func findTemplateCall(list *parse.ListNode) *parse.TemplateNode {
	if list == nil {
		return nil
	}
	for _, node := range list.Nodes {
		var branch *parse.BranchNode
		switch node := node.(type) {
		case *parse.TemplateNode:
			return node
		case *parse.IfNode:
			branch = &node.BranchNode
		case *parse.RangeNode:
			branch = &node.BranchNode
		case *parse.WithNode:
			branch = &node.BranchNode
		default:
			continue
		}
		if call := findTemplateCall(branch.List); call != nil {
			return call
		}
		if call := findTemplateCall(branch.ElseList); call != nil {
			return call
		}
	}
	return nil
}

func renderMarkdown(view View, overrides []*template.Template) (string, error) {
	tmpl, err := template.New("default.tmpl").Funcs(template.FuncMap{"plain": plainText}).Parse(defaultTemplate)
	if err != nil {
		return "", fmt.Errorf("parse Markdown template: %w", err)
	}
	for _, section := range overrides {
		if _, err := tmpl.AddParseTree(section.Name(), section.Tree); err != nil {
			return "", fmt.Errorf("override section %s: %w", section.Name(), err)
		}
	}

	var output strings.Builder
	for _, section := range view.Sections {
		if err := tmpl.ExecuteTemplate(&output, section, view); err != nil {
			return "", fmt.Errorf("render section %s: %w", section, err)
		}
	}

	return output.String(), nil
}
