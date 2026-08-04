package internal

import (
	"context"

	"github.com/driedxml/parser/api"
)

func ReadElement(p *Parser, ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool {
	return false
}
