// Package json implements JSON traversal using the 'jsontext' interface.
package json

import (
	"encoding/json/jsontext"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
)

var KIND_MAP = map[byte]string{
	'{': "START_OBJECT",
	'}': "ENDED_OBJECT",
	'[': "START_ARRAY",
	']': "ENDED_ARRAY",
	'"': "VALUE_STRING",
	't': "VALUE_TRUE",
	'f': "VALUE_FALSE",
	'0': "VALUE_NUMBER",
	'n': "VALUE_NULL",
}

func Parse(
	reader io.Reader,
	options jsontext.Options,
	action func(
		byte,
		[]string,
		int,
		interface{},
	) (
		interface{},
		error,
	),
) (err error) {
	var token, curr jsontext.Token
	var point jsontext.Pointer
	var kind, peek jsontext.Kind
	var paths []string
	var depth int

	parser := jsontext.NewDecoder(reader, options)

loop:
	for {
		token, err = parser.ReadToken()
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}
		point = parser.StackPointer()
		depth = parser.StackDepth()

		curr = token.Clone()
		kind = token.Kind()
		paths = slices.Collect(point.Tokens())
		switch kind {
		case '"':
			peek = parser.PeekKind()
			switch peek {
			case '{':
				fallthrough
			case '[':
				continue loop
			case 'n':
				fallthrough
			case 't':
				fallthrough
			case 'f':
				fallthrough
			case '0':
				fallthrough
			case '"':
				if curr.String() == point.LastToken() {
					continue loop
				}
			}
			action(byte(kind), paths, depth, curr.String())
		case 't':
			action(byte(kind), paths, depth, true)
		case 'f':
			action(byte(kind), paths, depth, false)
		case '0':
			if strings.Contains(curr.String(), ".") {
				var f3 float32
				var f6 float64
				f3, err = curr.Float32()
				if err != nil {
					if errors.Is(err, strconv.ErrRange) {
						f6, err = curr.Float()
						if err != nil {
							return
						}
						action(byte(kind), paths, depth, f6)
					}
				} else {
					action(byte(kind), paths, depth, f3)
				}
			} else {
				var si int64
				var ui uint64
				si, err = curr.Int()
				if err != nil {
					if errors.Is(err, strconv.ErrSyntax) {
						return
					} else if errors.Is(err, strconv.ErrRange) {
						ui, err = curr.Uint()
						if err != nil {
							return
						}
						action(byte(kind), paths, depth, ui)
					}
				} else {
					action(byte(kind), paths, depth, si)
				}
			}
		case 'n':
			action(byte(kind), paths, depth, nil)
		case '{':
			fallthrough
		case '}':
			fallthrough
		case '[':
			fallthrough
		case ']':
		}
	}
	return nil
}
