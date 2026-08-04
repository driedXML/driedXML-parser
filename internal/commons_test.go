package internal

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsNameStartChar(t *testing.T) {
	testSuits := []testCase{
		{r: 'A', accept: true},
		{r: 'Z', accept: true},
		{r: '1', accept: false},
		{r: 'a', accept: true},
		{r: 'z', accept: true},
		{r: 0xBF, accept: false},
		{r: 0xC0, accept: true},
		{r: 0xD6, accept: true},
		{r: 0xD7, accept: false},

		{r: 0xF8, accept: true},

		{r: '_', accept: false},
		{r: '-', accept: false},
		{r: '.', accept: false},
		{r: ':', accept: false},
	}

	for i, tc := range testSuits {
		t.Run("test_name_start_char_"+strconv.Itoa(i), func(t *testing.T) {
			assert.Equal(t, tc.accept, isNameStartChar(tc.r))
		})
	}
}

func TestIsNameChar(t *testing.T) {
	testSuits := []testCase{
		{r: 'A', accept: true},
		{r: 'Z', accept: true},
		{r: '1', accept: true},
		{r: 'a', accept: true},
		{r: 'z', accept: true},
		{r: 0xBF, accept: false},
		{r: 0xC0, accept: true},
		{r: 0xD6, accept: true},
		{r: 0xD7, accept: false},

		{r: 0xF8, accept: true},

		{r: '_', accept: true},
		{r: '-', accept: true},
		{r: '.', accept: true},
		{r: ':', accept: false},
	}

	for i, tc := range testSuits {
		t.Run("test_name_char_"+strconv.Itoa(i), func(t *testing.T) {
			assert.Equal(t, tc.accept, isNameChar(tc.r))
		})
	}
}

type testCase struct {
	r      rune
	accept bool
}
