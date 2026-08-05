package internal

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/driedxml/parser/api"
)

func ReadStartOrEmptyElement(p *Parser, ctx context.Context, tokChan chan<- api.Token, errorChan chan<- error) bool {
	select {
	case <-ctx.Done():
		return false
	default:
	}

	elementStartPos := api.Position{
		Line:   p.line,
		Column: p.pos,
	}

	if !readStartTag(p, ctx, errorChan) {
		return false
	}

	elementContent := createStartElementContent(elementStartPos)

	if !readElementName(p, ctx, elementContent, errorChan) {
		return false
	}

	if !readSpace(p, ctx, errorChan, true) {
		return false
	}

	token := elementContent.build()

	select {
	case <-ctx.Done():
		return false
	case tokChan <- token:
	}
	return true
}

func readElementName(p *Parser, ctx context.Context, content *startElementContent, errorChan chan<- error) bool {

	var prefix string
	var localPart string
	var err error

	pos := api.Position{
		Line:   p.line,
		Column: p.pos,
	}

	if prefix, err = readName(pos, p); err != nil {
		select {
		case <-ctx.Done():
		case errorChan <- err:
		}
		return false
	}

	r, err := p.readRune()
	if err != nil {
		select {
		case <-ctx.Done():
		case errorChan <- fmt.Errorf("%w %s near the position %v", ErrReading,
			err.Error(),
			api.Position{
				Line:   p.line,
				Column: p.pos,
			}):
		}
		return false

	}
	if r != ':' {
		select {
		case <-ctx.Done():
		case errorChan <- fmt.Errorf("%w %s near the position %v", ErrUnexpectedSymbol,
			fmt.Sprintf(" expecting ':' found %s ", string(r)), pos):
		}
		return false
	}

	if localPart, err = readName(pos, p); err != nil {
		select {
		case <-ctx.Done():
		case errorChan <- err:
		}
		return false
	}

	content.elementName = api.ElementName{
		Prefix:    prefix,
		LocalPart: localPart,
	}
	return true
}

func readSpace(p *Parser, ctx context.Context, errorChan chan<- error, requred bool) bool {
	var found bool
	for {
		if r, err := p.readRune(); err != nil {
			pos := api.Position{
				Line:   p.line,
				Column: p.pos,
			}
			var resultErr error
			if err == io.EOF {
				resultErr = fmt.Errorf("%w near ther position %v", ErrEOFParsing,
					pos)
			} else {
				resultErr = fmt.Errorf("%w '%s' near ther position %v", ErrReading,
					err.Error(),
					pos)
			}
			select {
			case <-ctx.Done():
			case errorChan <- resultErr:
			}
			return false
		} else {
			if isRuneSpace(r) {
				found = true
				continue
			}
			p.unreadRune(r)
			if !found && requred {
				pos := api.Position{
					Line:   p.line,
					Column: p.pos,
				}
				select {
				case <-ctx.Done():
				case errorChan <- fmt.Errorf("%w %s near the position %v", ErrUnexpectedSymbol,
					fmt.Sprintf(" expected SPACE, found %s ", string(r)), pos):
				}
			}

			break
		}
	}
	return found
}

func readName(pos api.Position, p *Parser) (string, error) {
	var name strings.Builder

	r, err := p.readRune()

	if err != nil {
		return "", fmt.Errorf("%w '%s' at position %v", ErrReading,
			err.Error(),
			pos)
	}

	if !isNameStartChar(r) {
		return "", fmt.Errorf("%w '%s' at position %v", ErrUnexpectedSymbol,
			string(r),
			pos)
	}

	name.WriteRune(r)

	for {
		r, err := p.readRune()

		if err != nil {
			if err == io.EOF {
				return name.String(), nil
			}
			return "", fmt.Errorf("%w '%s' at position %v", ErrReading,
				err.Error(),
				pos)
		}
		if isNameChar(r) {
			name.WriteRune(r)
			continue
		} else {
			p.unreadRune(r)
			break
		}
	}
	return name.String(), nil
}

type startElementContent struct {
	pos                  api.Position
	elementName          api.ElementName
	NSAttributes         []api.NSAttribute
	PrefixAttributes     []api.PrefixAttribute
	UnPrefixedAttributes []api.UnPrefixedAttribute
	isEmpty              bool
}

func (cnt *startElementContent) build() any {
	if cnt.isEmpty {
		return api.EmptyElement{
			Position:             cnt.pos,
			ElementName:          cnt.elementName,
			NSAttributes:         cnt.NSAttributes,
			PrefixAttributes:     cnt.PrefixAttributes,
			UnPrefixedAttributes: cnt.UnPrefixedAttributes,
		}
	}

	return api.StartElement{
		Position:             cnt.pos,
		ElementName:          cnt.elementName,
		NSAttributes:         cnt.NSAttributes,
		PrefixAttributes:     cnt.PrefixAttributes,
		UnPrefixedAttributes: cnt.UnPrefixedAttributes,
	}
}

func createStartElementContent(pos api.Position) *startElementContent {
	return &startElementContent{
		pos: pos,
	}
}

func readStartTag(p *Parser, ctx context.Context, errorChan chan<- error) bool {
	bytes, err := p.rb.Peek(StartElementLength)
	pos := api.Position{
		Line:   p.line,
		Column: p.pos,
	}

	if err != nil {
		select {
		case <-ctx.Done():
		case errorChan <- fmt.Errorf("%w '%s' at position %v", ErrReading,
			err.Error(),
			pos):
		}
		return false
	}

	if StartElement != string(bytes) {
		select {
		case <-ctx.Done():
		case errorChan <- fmt.Errorf("%w '%s' at position %v", ErrUnexpectedSymbol, string(bytes), pos):
		}
		return false
	}
	p.acceptSymbols(bytes)
	return true
}
