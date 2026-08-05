package internal

import (
	"context"
	"strings"

	"github.com/driedxml/parser/api"
)

func ReadWhiteSpace(ctx context.Context, p *Parser, tokChan chan<- api.Token, errorChan chan<- error) {

	select {
	case <-ctx.Done():
		return
	default:
	}

	var stringBld strings.Builder
	var counter int
	var err error
	var r []byte

	var position = api.Position{
		Line:   p.line,
		Column: p.pos,
	}

	for {
		stringBld.Reset()
		for counter = 0; counter < MaxTokenSize; counter++ {
			if r, err = p.rb.Peek(1); err != nil || !isSpace(r[0]) {
				break
			}

			stringBld.WriteByte(r[0])
			p.acceptSymbols(r)
		}

		if counter != 0 {
			select {
			case <-ctx.Done():
				return
			case tokChan <- api.WhiteSpace{
				Position: position,
				Value:    stringBld.String(),
			}:
				if counter != MaxTokenSize {
					return
				}
				position = api.Position{
					Line:   p.line,
					Column: p.pos,
				}
				continue
			}
		} else {
			return
		}
	}
}
