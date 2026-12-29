// Package json implements JSON traversal using the 'jsontext' interface.
package json

import (
	"encoding/json/jsontext"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/pangduckwai/sea9go/pkg/traverse"
)

func Traverse(
	reader io.Reader,
	options jsontext.Options,
	action func(
		traverse.NodeType, // node type
		[]string, // path
		interface{}, // value
	) (
		interface{}, // processed value
		error,
	),
) (err error) {
	var token, curr jsontext.Token
	var point jsontext.Pointer
	var kind, peek jsontext.Kind
	var paths []string

	parser := jsontext.NewDecoder(reader, options)

loop:
	for {
		token, err = parser.ReadToken()
		if err != nil {
			if err == io.EOF {
				err = nil
				break
			}
			return err
		}
		point = parser.StackPointer()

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
			_, err = action(traverse.STRING, paths, curr.String()) // TODO TEMP
		case 't':
			_, err = action(traverse.BOOL, paths, true)
		case 'f':
			_, err = action(traverse.BOOL, paths, false)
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
						_, err = action(traverse.NUMERIC, paths, f6)
					}
				} else {
					_, err = action(traverse.NUMERIC, paths, f3)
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
						_, err = action(traverse.NUMERIC, paths, ui)
					}
				} else {
					_, err = action(traverse.NUMERIC, paths, si)
				}
			}
		case 'n':
			_, err = action(traverse.NULL, paths, nil)
		case '{':
			_, err = action(traverse.OBJT, paths, token)
		case '}':
			_, err = action(traverse.OBJT_END, paths, nil)
		case '[':
			_, err = action(traverse.LIST, paths, token)
		case ']':
			_, err = action(traverse.LIST_END, paths, nil)
		}
		if err != nil {
			break
		}
	}
	return
}
