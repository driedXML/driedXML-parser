package internal

import (
	"context"
	"fmt"
	"io"

	"github.com/driedxml/parser/api"
)

func ReadDocument(ctx context.Context, p *Parser, tokChan chan<- api.Token, errorChan chan<- error) {
	select {
	case <-ctx.Done():
		return
	default:
	}

	bytes, _ := p.rb.Peek(DriedXMLDeclLength)
	if string(bytes) == DriedXMLDecl {
		ReadProlog(ctx, p, tokChan, errorChan)
	}

	for {
		ReadMisc(ctx, p, tokChan, errorChan)

		if content, err := p.rb.Peek(1); err == io.EOF {
			break
		} else {
			select {
			case <-ctx.Done():
				return
			case errorChan <- fmt.Errorf("%w '%s' at position %v", ErrUnexpectedSymbol,
				string(content),
				api.Position{
					Line:   p.line,
					Column: p.pos,
				}):
				return
			}
		}
	}
}
