package internal_test

import (
	"context"
	"strings"
	"testing"

	"github.com/driedxml/parser/api"
	"github.com/driedxml/parser/internal"
	"github.com/stretchr/testify/require"
)

func TestReadMiscFn(t *testing.T) {

	t.Run("whiteSpaceReadFn invoked", func(t *testing.T) {
		parser := internal.NewParser(strings.NewReader("     \n\t\r   \t\n"))

		tokChan := make(chan api.Token, 1)
		errorChan := make(chan error, 1)

		ctx := context.Background()

		internal.ReadMisc(ctx, parser, tokChan, errorChan)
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
		value := "<!--comment-asdas--c-->"

		parser := internal.NewParser(strings.NewReader(value))

		tokChan := make(chan api.Token, 1)
		errorChan := make(chan error, 1)

		ctx := context.Background()

		internal.ReadMisc(ctx, parser, tokChan, errorChan)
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
		value := "a"

		parser := internal.NewParser(strings.NewReader(value))

		tokChan := make(chan api.Token, 1)
		errorChan := make(chan error, 1)

		ctx := context.Background()

		internal.ReadMisc(ctx, parser, tokChan, errorChan)
		require.Empty(t, tokChan)
		require.Empty(t, errorChan)
	})

	t.Run("eof", func(t *testing.T) {
		value := ""

		parser := internal.NewParser(strings.NewReader(value))

		tokChan := make(chan api.Token, 1)
		errorChan := make(chan error, 1)

		ctx := context.Background()

		internal.ReadMisc(ctx, parser, tokChan, errorChan)
		require.Empty(t, tokChan)
		require.Empty(t, errorChan)
	})

	t.Run("commentReadFn invoked 2", func(t *testing.T) {
		value := "<!--comment-aasdasd sdas--c-->"

		repeatCount := 2

		parser := internal.NewParser(strings.NewReader(strings.Repeat(value, repeatCount)))

		tokChan := make(chan api.Token, repeatCount)
		errorChan := make(chan error, 1)

		ctx := context.Background()

		internal.ReadMisc(ctx, parser, tokChan, errorChan)

		for i := 0; i < repeatCount; i++ {
			tok := <-tokChan
			ws, ok := tok.(api.Comment)
			require.Truef(t, ok, "expected Comment, got %T", tok)
			require.Equalf(t, value, ws.Value, "unexpected comment value")
			require.Equalf(t, ws.Column, 1+i*len(value), "unexpected column value")
			require.Equalf(t, ws.Line, 1, "unexpected line value")
		}

		require.Empty(t, errorChan)
	})
}
