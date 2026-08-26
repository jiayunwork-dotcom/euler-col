package report

import (
	"fmt"
	"strings"
)

type Section struct {
	Title string
	Body  []string
}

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

func RuleText(name, detail string) string {
	return fmt.Sprintf("- %s: %s", name, detail)
}

func Separator() string {
	return strings.Repeat("=", 60)
}

func ThinSeparator() string {
	return strings.Repeat("-", 40)
}

func Bullet(lines []string) []string {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		out = append(out, "• "+l)
	}
	return out
}

func JoinNonEmpty(lines []string) string {
	var keep []string
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			keep = append(keep, l)
		}
	}
	return strings.Join(keep, "\n")
}
