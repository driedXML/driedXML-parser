package internal_test

import (
	"context"
	"strings"
	"testing"

	"github.com/driedxml/parser/api"
	"github.com/driedxml/parser/internal"
	"github.com/driedxml/parser/internal/mocks"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestReadMiscFn(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	t.Run("whiteSpaceReadFn invoked", func(t *testing.T) {
		mockParserDelegate := mocks.NewMockParserDelegate(ctrl)
		parser := internal.NewParserDelegate(strings.NewReader("     \n\t\r   \t\n"), mockParserDelegate)

		tokChan := make(chan api.Token, 1)
		errorChan := make(chan error, 1)

		ctx := context.Background()

		mockParserDelegate.EXPECT().ReadWhiteSpace(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
			func(ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool {
				return internal.ReadWhiteSpace(parser, ctx, tokChan, errorChan)
			}).Times(1)

		result := internal.ReadMisc(parser, ctx, tokChan, errorChan)
		require.True(t, result)
		require.NotEmpty(t, tokChan)
		tok := <-tokChan

		ws, ok := tok.(api.WhiteSpace)
		require.Truef(t, ok, "expected WhiteSpace, got %T", tok)
		require.Equalf(t, "     \n\t\r   \t\n", ws.Value, "unexpected white space value")
		require.Equalf(t, ws.Column, 1, "unexpected column value")
		require.Equalf(t, ws.Line, 1, "unexpected line value")
		require.Empty(t, errorChan)
	})

	t.Run("commentReadFn invoked", func(t *testing.T) {
		mockParserDelegate := mocks.NewMockParserDelegate(ctrl)
		value := "<!--comment-asdas--c-->"

		parser := internal.NewParserDelegate(strings.NewReader(value), mockParserDelegate)

		tokChan := make(chan api.Token, 1)
		errorChan := make(chan error, 1)

		ctx := context.Background()

		mockParserDelegate.EXPECT().ReadComment(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
			func(ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool {
				return internal.ReadComment(parser, ctx, tokChan, errorChan)
			}).Times(1)

		result := internal.ReadMisc(parser, ctx, tokChan, errorChan)
		require.True(t, result)
		require.NotEmpty(t, tokChan)
		tok := <-tokChan

		ws, ok := tok.(api.Comment)
		require.Truef(t, ok, "expected Comment, got %T", tok)
		require.Equalf(t, value, ws.Value, "unexpected comment value")
		require.Equalf(t, ws.Column, 1, "unexpected column value")
		require.Equalf(t, ws.Line, 1, "unexpected line value")
		require.Empty(t, errorChan)
	})

	t.Run("misc not found", func(t *testing.T) {
		mockParserDelegate := mocks.NewMockParserDelegate(ctrl)
		value := "a"

		parser := internal.NewParserDelegate(strings.NewReader(value), mockParserDelegate)

		tokChan := make(chan api.Token, 1)
		errorChan := make(chan error, 1)

		ctx := context.Background()

		result := internal.ReadMisc(parser, ctx, tokChan, errorChan)
		require.False(t, result)
		require.Empty(t, tokChan)
		require.Empty(t, errorChan)
	})

	t.Run("eof", func(t *testing.T) {
		mockParserDelegate := mocks.NewMockParserDelegate(ctrl)
		value := ""

		parser := internal.NewParserDelegate(strings.NewReader(value), mockParserDelegate)

		tokChan := make(chan api.Token, 1)
		errorChan := make(chan error, 1)

		ctx := context.Background()

		result := internal.ReadMisc(parser, ctx, tokChan, errorChan)
		require.False(t, result)
		require.Empty(t, tokChan)
		require.Empty(t, errorChan)
	})

	t.Run("commentReadFn invoked 2", func(t *testing.T) {
		mockParserDelegate := mocks.NewMockParserDelegate(ctrl)
		value := "<!--comment-asdas--c-->"

		parser := internal.NewParserDelegate(strings.NewReader(value+value), mockParserDelegate)

		tokChan := make(chan api.Token, 2)
		errorChan := make(chan error, 1)

		ctx := context.Background()

		mockParserDelegate.EXPECT().ReadComment(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
			func(ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool {
				return internal.ReadComment(parser, ctx, tokChan, errorChan)
			}).Times(2)

		var result bool

		result = internal.ReadMisc(parser, ctx, tokChan, errorChan)

		tok := <-tokChan

		ws, ok := tok.(api.Comment)
		require.Truef(t, ok, "expected Comment, got %T", tok)
		require.Equalf(t, value, ws.Value, "unexpected comment value")
		require.Equalf(t, ws.Column, 1, "unexpected column value")
		require.Equalf(t, ws.Line, 1, "unexpected line value")

		tok = <-tokChan

		ws, ok = tok.(api.Comment)
		require.Truef(t, ok, "expected Comment, got %T", tok)
		require.Equalf(t, value, ws.Value, "unexpected comment value")
		require.Equalf(t, ws.Column, 24, "unexpected column value")
		require.Equalf(t, ws.Line, 1, "unexpected line value")

		require.True(t, result)
		require.Empty(t, errorChan)
	})
}
