package internal_test

import (
	"context"
	"strings"
	"testing"

	"github.com/driedxml/parser/api"
	"github.com/driedxml/parser/internal"
	"github.com/stretchr/testify/require"
)

func TestReadDocumentFn(t *testing.T) {

	t.Run("ctx is cancelled", func(t *testing.T) {
		parser := internal.NewParser(strings.NewReader(""))

		tokChan := make(chan api.Token, 1)
		errorChan := make(chan error, 1)

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		internal.ReadDocument(ctx, parser, tokChan, errorChan)

		require.Empty(t, tokChan)
		require.Empty(t, errorChan)
	})
}
