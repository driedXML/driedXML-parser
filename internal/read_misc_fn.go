package internal

import (
	"context"
	"io"

	"github.com/driedxml/parser/api"
)

func ReadMisc(p *Parser, ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool {
	bytes, err := p.rb.Peek(1)
	if len(bytes) == 0 && err == io.EOF {
		return false
	}
	content := string(bytes)

	switch {
	case content == StartElement:
		return p.parserDelegate.ReadComment(ctx, tokChan, errorChan)
	case isSpace(content[0]):
		return p.parserDelegate.ReadWhiteSpace(ctx, tokChan, errorChan)
	}
	return false
}
