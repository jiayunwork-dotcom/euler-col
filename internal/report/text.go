package report

import (
	"fmt"
	"strings"
)

// Section 是一个带标题的文本区块。
type Section struct {
	// Title 是区块标题。
	Title string
	// Body 是区块正文行。
	Body []string
}

// String 渲染区块：标题、空行、正文。
func (s *Section) String() string {
	var b strings.Builder
	b.WriteString(s.Title)
	b.WriteString("\n")
	for _, l := range s.Body {
		b.WriteString(l)
		b.WriteString("\n")
	}
	return b.String()
}

// RuleText 返回一条交叉规则的描述文本（不编号）。
func RuleText(name, detail string) string {
	return fmt.Sprintf("- %s: %s", name, detail)
}

// Separator 返回一条分隔线（等号，宽度 60）。
func Separator() string {
	return strings.Repeat("=", 60)
}

// ThinSeparator 返回细分隔线（减号，宽度 40）。
func ThinSeparator() string {
	return strings.Repeat("-", 40)
}

// Bullet 把若干行转成带圆点的列表行。
func Bullet(lines []string) []string {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		out = append(out, "• "+l)
	}
	return out
}

// JoinNonEmpty 把非空行用换行拼接成一段文本。
func JoinNonEmpty(lines []string) string {
	var keep []string
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			keep = append(keep, l)
		}
	}
	return strings.Join(keep, "\n")
}
