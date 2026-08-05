package internal

import (
	"context"
	"io"

	"github.com/driedxml/parser/api"
)

func ReadMisc(ctx context.Context, p *Parser, tokChan chan<- api.Token, errorChan chan<- error) bool {
	miscFound := false

LOOP:
	for {
		bytes, err := p.rb.Peek(1)
		if len(bytes) == 0 && err == io.EOF {
			break
		}
		content := string(bytes)
		switch {
		case content == StartElement:
			commentFound := p.parserDelegate.ReadComment(ctx, tokChan, errorChan)
			miscFound = miscFound || commentFound
		case isSpace(content[0]):
			whiteSpaceFound := p.parserDelegate.ReadWhiteSpace(ctx, tokChan, errorChan)
			miscFound = miscFound || whiteSpaceFound
		default:
			break LOOP
		}
	}

	return miscFound
}
