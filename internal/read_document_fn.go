package internal

import (
	"context"
	"fmt"
	"io"

	"github.com/driedxml/parser/api"
)

func ReadDocument(p *Parser, ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool {
	select {
	case <-ctx.Done():
		return false
	default:
	}
	p.parserDelegate.ReadProlog(ctx, tokChan, errorChan)

	found := false

	for {
		iterationResult := p.parserDelegate.ReadMisc(ctx, tokChan, errorChan)

		if content, err := p.rb.Peek(1); err == io.EOF {
			break
		} else if !iterationResult {
			select {
			case <-ctx.Done():
				return false
			case errorChan <- fmt.Errorf("%w '%s' at position %v", ErrUnexpectedSymbol,
				string(content),
				api.Position{
					Line:   p.line,
					Column: p.pos,
				}):
				return found
			}
		}

		found = found || iterationResult
	}
	return found
}
