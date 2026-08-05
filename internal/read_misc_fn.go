package internal

import (
	"context"
	"io"

	"github.com/driedxml/parser/api"
)

func ReadMisc(ctx context.Context, p *Parser, tokChan chan<- api.Token, errorChan chan<- error) {

LOOP:
	for {
		bytes, err := p.rb.Peek(CommentStartLength)
		if len(bytes) == 0 && err == io.EOF {
			break
		}
		content := string(bytes)
		switch {
		case content == CommentStart:
			ReadComment(ctx, p, tokChan, errorChan)
		case isSpace(content[0]):
			ReadWhiteSpace(ctx, p, tokChan, errorChan)
		default:
			break LOOP
		}
	}
}
