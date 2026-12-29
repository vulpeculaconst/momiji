package richtext

import (
	"strings"
	"unicode/utf8"
)

// PlainText extracts clean FTS5-friendly prose from doc: blocks are separated
// by "\n\n", hardBreak emits "\n", and table cells are separated by a single
// space " ". Zero JSON syntax, mark names, or link URLs are emitted.
func PlainText(doc *Document) string {
	if doc == nil || len(doc.Content) == 0 {
		return ""
	}
	return joinBlocks(doc.Content)
}

// PlainTextFromStored parses a persisted RichDoc JSON or legacy plain-text
// string and returns its FTS5 plain text. Empty or unparseable inputs return
// the empty string "".
func PlainTextFromStored(raw string) string {
	doc, err := ParseStoredLegacy(raw)
	if err != nil || doc == nil {
		return ""
	}
	return PlainText(doc)
}

// VisibleRuneCount counts the Unicode code points (runes) in PlainText(doc).
func VisibleRuneCount(doc *Document) int {
	return utf8.RuneCountInString(PlainText(doc))
}

func joinBlocks(nodes []Node) string {
	if len(nodes) == 0 {
		return ""
	}
	var parts []string
	for i := range nodes {
		s := extractNodeText(&nodes[i])
		if s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, "\n\n")
}

func extractNodeText(n *Node) string {
	switch n.Type {
	case NodeText:
		return n.Text
	case NodeHardBreak:
		return "\n"
	case NodeRuby:
		base, _ := n.Attrs["base"].(string)
		rt, _ := n.Attrs["rt"].(string)
		if base == "" {
			return ""
		}
		if rt == "" {
			return base
		}
		return base + "(" + rt + ")"
	case NodeCallout:
		title, _ := n.Attrs["title"].(string)
		body := joinBlocks(n.Content)
		if title != "" && body != "" {
			return title + "\n\n" + body
		}
		if title != "" {
			return title
		}
		return body
	case NodeHorizontalRule:
		return ""
	case NodeParagraph, NodeHeading, NodeCodeBlock:
		var b strings.Builder
		for i := range n.Content {
			b.WriteString(extractNodeText(&n.Content[i]))
		}
		return b.String()
	case NodeTableRow:
		var cells []string
		for i := range n.Content {
			cellText := extractNodeText(&n.Content[i])
			if cellText != "" {
				cells = append(cells, cellText)
			}
		}
		return strings.Join(cells, " ")
	default:
		return joinBlocks(n.Content)
	}
}
