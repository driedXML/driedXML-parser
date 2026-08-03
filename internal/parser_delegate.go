package internal

import (
	"context"

	_ "github.com/golang/mock/gomock"
	_ "github.com/golang/mock/mockgen/model"

	"github.com/driedxml/parser/api"
)

//go:generate mockgen -destination "./mocks/$GOFILE" -package mocks . ParserDelegate
type ParserDelegate interface {
	ReadDocument(ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool
	ReadProlog(ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool
	ReadComment(ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool
	ReadWhiteSpace(ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool
	ReadMisc(ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool
}

type delegate struct {
	readDocumentFn   ProcessingFn
	readPrologFn     ProcessingFn
	readCommentFn    ProcessingFn
	readWhiteSpaceFn ProcessingFn
	readMiscFn       ProcessingFn
}

func (d *delegate) ReadDocument(ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool {
	return d.readDocumentFn(ctx, tokChan, errorChan)
}

func (d *delegate) ReadProlog(ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool {
	return d.readPrologFn(ctx, tokChan, errorChan)
}

func (d *delegate) ReadComment(ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool {
	return d.readCommentFn(ctx, tokChan, errorChan)
}

func (d *delegate) ReadWhiteSpace(ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool {
	return d.readWhiteSpaceFn(ctx, tokChan, errorChan)
}

func (d *delegate) ReadMisc(ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool {
	return d.readMiscFn(ctx, tokChan, errorChan)
}

func createDelegate(p *Parser) ParserDelegate {
	return &delegate{
		readDocumentFn: func(ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool {
			return ReadDocument(p, ctx, tokChan, errorChan)
		},
		readPrologFn: func(ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool {
			return ReadProlog(p, ctx, tokChan, errorChan)
		},
		readCommentFn: func(ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool {
			return ReadComment(p, ctx, tokChan, errorChan)
		},
		readWhiteSpaceFn: func(ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool {
			return ReadWhiteSpace(p, ctx, tokChan, errorChan)
		},
		readMiscFn: func(ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool {
			return ReadMisc(p, ctx, tokChan, errorChan)
		},
	}
}
