package logfile

import (
	"log/slog"
	"strconv"
	"strings"
	"time"
)

type Line struct {
	ID      int64      `json:"id"`
	Time    time.Time  `json:"time"`
	Level   slog.Level `json:"level"`
	Message string     `json:"message"`
	Detail  string     `json:"detail,omitempty"`
}

func parse(text string) (line Line, ok bool) {
	id, rest, _ := strings.Cut(text, " ")
	at, rest, _ := strings.Cut(strings.TrimPrefix(rest, "time="), " ")
	level, rest, _ := strings.Cut(strings.TrimPrefix(rest, "level="), " ")
	rest = strings.TrimPrefix(rest, "msg=")

	var err error
	if line.ID, err = strconv.ParseInt(id, 10, 64); err != nil {
		return line, false
	}
	if line.Time, err = time.Parse(time.RFC3339, at); err != nil {
		return line, false
	}
	if line.Level.UnmarshalText([]byte(level)) != nil {
		return line, false
	}
	if quoted, err := strconv.QuotedPrefix(rest); err == nil {
		line.Message, _ = strconv.Unquote(quoted)
		line.Detail = strings.TrimSpace(rest[len(quoted):])
	} else {
		line.Message, line.Detail, _ = strings.Cut(rest, " ")
	}
	return line, true
}
