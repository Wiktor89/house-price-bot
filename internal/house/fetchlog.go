package house

import (
	"fmt"
	"strings"
)

type FetchLog struct {
	lines []string
}

func NewFetchLog() *FetchLog {
	return &FetchLog{}
}

func (l *FetchLog) Add(format string, args ...any) {
	if l == nil {
		return
	}
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

func (l *FetchLog) Text() string {
	if l == nil || len(l.lines) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\n### Лог\n")
	for _, line := range l.lines {
		b.WriteString("- ")
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return b.String()
}
