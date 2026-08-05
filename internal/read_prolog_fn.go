package internal

import (
	"context"
	"fmt"

	"github.com/driedxml/parser/api"
)

func ReadProlog(ctx context.Context, p *Parser, tokChan chan<- api.Token, errorChan chan<- error) {
	select {
	case <-ctx.Done():
		return
	default:
	}

	bytes, _ := p.rb.Peek(DriedXMLDeclLength)

	if DriedXMLDecl != string(bytes) {
		select {
		case <-ctx.Done():
		case errorChan <- fmt.Errorf("%w '%s' at position %v", ErrUnexpectedSymbols,
			string(bytes),
			api.Position{
				Line:   p.line,
				Column: p.pos,
			}):
		}
		return
	}

	_, _ = p.rb.Discard(DriedXMLDeclLength)

	token := api.DriedXMLDecl{
		Position: api.Position{
			Line:   p.line,
			Column: p.pos,
		},
	}
	p.pos += DriedXMLDeclLength
	select {
	case <-ctx.Done():
	case tokChan <- token:
	}
}
