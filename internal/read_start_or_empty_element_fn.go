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

	if err := readStartTag(p); err != nil {
		select {
		case <-ctx.Done():
		case errorChan <- err:
		}
		return false
	}

	elementContent := createStartElementContent(elementStartPos)

	if elementName, err := readElementName(p); err != nil {
		select {
		case <-ctx.Done():
		case errorChan <- err:
		}
		return false
	} else {
		elementContent.elementName = elementName
	}

	pos := api.Position{
		Line:   p.line,
		Column: p.pos,
	}
	if ok, err := readSpace(p); err != nil {
		nextRune, _ := p.readRune()

		select {
		case <-ctx.Done():
			return false
		case errorChan <- fmt.Errorf("%w %s at position %v", ErrUnexpectedSymbol,
			fmt.Sprintf(" expecting WhiteSpace found %s ", string(nextRune)),
			pos):
		}
	} else {
		if !ok {
			r, _ := p.readRune()
			select {
			case <-ctx.Done():
				return false
			case errorChan <- fmt.Errorf("%w %s at position %v", ErrUnexpectedSymbol,
				fmt.Sprintf(" expecting WhiteSpace found %s ", string(r)),
				pos):
			}
		}
	}

	token := elementContent.build()

	select {
	case <-ctx.Done():
		return false
	case tokChan <- token:
	}
	return true
}

func readElementName(p *Parser) (api.ElementName, error) {
	pos := api.Position{
		Line:   p.line,
		Column: p.pos,
	}

	var prefix string
	var localPart string
	var err error

	if prefix, err = readName(pos, p); err != nil {
		return api.ElementName{}, err
	}

	r, err := p.readRune()
	if err != nil {
		return api.ElementName{}, fmt.Errorf("%w %s at position %v", ErrReading,
			err.Error(),
			pos)
	}
	if r != ':' {
		return api.ElementName{}, fmt.Errorf("%w %s at position %v", ErrUnexpectedSymbol,
			fmt.Sprintf(" expecting ':' found %s ", string(r)),
			pos)
	}

	if localPart, err = readName(pos, p); err != nil {
		return api.ElementName{}, err
	}

	return api.ElementName{
		Prefix:    prefix,
		LocalPart: localPart,
	}, nil
}

func readSpace(p *Parser) (bool, error) {
	var found bool
	for {
		if r, err := p.readRune(); err != nil {
			pos := api.Position{
				Line:   p.line,
				Column: p.pos,
			}
			if err == io.EOF {
				return false, fmt.Errorf("%w at position %v", ErrEOFParsing,
					pos)
			}

			return false, fmt.Errorf("%w '%s' at position %v", ErrReading,
				err.Error(),
				pos)
		} else {
			if isRuneSpace(r) {
				found = true
				continue
			}
			p.unreadRune(r)
			break
		}
	}
	return found, nil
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

func readStartTag(p *Parser) error {
	bytes, err := p.rb.Peek(StartElementLength)
	pos := api.Position{
		Line:   p.line,
		Column: p.pos,
	}
	if err != nil {
		return fmt.Errorf("%w '%s' at position %v", ErrReading,
			err.Error(),
			pos)
	}

	if StartElement != string(bytes) {
		return fmt.Errorf("%w '%s' at position %v", ErrUnexpectedSymbol, string(bytes), pos)
	}
	p.acceptSymbols(bytes)
	return nil
}
