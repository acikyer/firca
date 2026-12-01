package setup

import (
	"fmt"
	"io"
)

// printer writes console lines and keeps the first write error for the caller.
type printer struct {
	w    io.Writer
	lang string
	err  error
}

func (p *printer) say(key string, args ...any) {
	p.line(message(p.lang, key, args...))
}

func (p *printer) line(text string) {
	if p.err != nil {
		return
	}
	_, p.err = fmt.Fprintln(p.w, text)
}
