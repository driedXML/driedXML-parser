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

func TestReadStartOrEmptyElement(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	t.Run("ctx is cancelled", func(t *testing.T) {
		mockParserDelegate := mocks.NewMockParserDelegate(ctrl)
		parser := internal.NewParserDelegate(strings.NewReader(""), mockParserDelegate)

		tokChan := make(chan api.Token, 1)
		errorChan := make(chan error, 1)

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		internal.ReadStartOrEmptyElement(ctx, parser, tokChan, errorChan)
		require.Empty(t, tokChan)
		require.Empty(t, errorChan)
	})

	t.Run("element name is read", func(t *testing.T) {
		mockParserDelegate := mocks.NewMockParserDelegate(ctrl)
		parser := internal.NewParserDelegate(strings.NewReader("<abs:ab   >"), mockParserDelegate)

		tokChan := make(chan api.Token, 1)
		errorChan := make(chan error, 1)

		ctx := context.Background()

		internal.ReadStartOrEmptyElement(ctx, parser, tokChan, errorChan)
		require.Empty(t, errorChan)
		require.NotEmpty(t, tokChan)

		tok := <-tokChan
		se, ok := tok.(api.StartElement)
		require.Truef(t, ok, "expected StartElement, got %T", tok)

		require.Equalf(t, se.ElementName.LocalPart, "ab", "unexpected element name")
		require.Equalf(t, se.ElementName.Prefix, "abs", "unexpected prefix")
	})

	t.Run("empty element is read", func(t *testing.T) {
		mockParserDelegate := mocks.NewMockParserDelegate(ctrl)
		parser := internal.NewParserDelegate(strings.NewReader("<abs:ab   />"), mockParserDelegate)

		tokChan := make(chan api.Token, 1)
		errorChan := make(chan error, 1)

		ctx := context.Background()

		internal.ReadStartOrEmptyElement(ctx, parser, tokChan, errorChan)
		require.Empty(t, errorChan)
		require.NotEmpty(t, tokChan)

		tok := <-tokChan
		se, ok := tok.(api.EmptyElement)
		require.Truef(t, ok, "expected EmptyElement, got %T", tok)

		require.Equalf(t, se.ElementName.LocalPart, "ab", "unexpected element name")
		require.Equalf(t, se.ElementName.Prefix, "abs", "unexpected prefix")
	})

	t.Run("element name is wrong", func(t *testing.T) {
		mockParserDelegate := mocks.NewMockParserDelegate(ctrl)
		parser := internal.NewParserDelegate(strings.NewReader("<abs1 "), mockParserDelegate)

		tokChan := make(chan api.Token, 1)
		errorChan := make(chan error, 1)

		ctx := context.Background()

		internal.ReadStartOrEmptyElement(ctx, parser, tokChan, errorChan)
		require.NotEmpty(t, errorChan)
		require.Empty(t, tokChan)

		err := <-errorChan
		require.ErrorIsf(t, err, internal.ErrUnexpectedSymbol, "expected ErrUnexpectedSymbol %T", err)
	})
}
