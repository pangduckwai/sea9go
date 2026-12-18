// Package traverse implements traversal of `map[string]any` structures (e.g. from json/yaml).
package traverse

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var ShouldStop error = errors.New("traversal of the current branch should stop")

type NodeType int

const (
	LEAF NodeType = iota // 0
	STRING
	BOOL
	NUMERIC
	NULL
	LIST
	LIST_END
	OBJT
	OBJT_END
)

// Traverse traverse a map[string]interface{} (e.g. from yaml/json)
func Traverse(
	inp map[string]interface{},
	action func(
		NodeType, // node type
		[]string, // path
		interface{}, // value
	) (
		interface{},
		error,
	),
	keys ...string,
) (
	out map[string]interface{},
	err error,
) {
	var nxt map[string]interface{}
	out = make(map[string]interface{})
	for k, v := range inp {
		nxt, err = _traverse(k, v, action, keys...)
		if err != nil {
			break
		}
		out[k] = nxt
	}
	return
}

func _traverse(
	key string,
	ifc interface{},
	action func(
		NodeType, // node type
		[]string, // keys
		interface{}, // value
	) (
		interface{},
		error,
	),
	keys ...string,
) (
	out map[string]interface{},
	err error,
) {
	keys = append(keys, key)
	out = make(map[string]interface{})
	switch typ := ifc.(type) {
	case map[string]interface{}:
		var trm interface{}
		trm, err = action(OBJT, keys, ifc)
		if err != nil && err == ShouldStop && trm != nil {
			out[key] = trm
			err = nil
			break
		}
		var nxt map[string]interface{}
		nxt, err = Traverse(typ, action, keys...)
		if err != nil {
			break
		}
		out[key] = nxt
	case []interface{}:
		var itm interface{}
		itm, err = action(LIST, keys, ifc)
		if err != nil && err == ShouldStop && itm != nil {
			out[key] = itm
			err = nil
			break
		}
		nxt := make([]interface{}, len(typ))
		for i, f := range typ {
			itm, err = __traverse(f, action, append(keys, strconv.Itoa(i))...)
			if err != nil {
				err = fmt.Errorf("[%v][%v]%v", key, i, err)
				break
			}
			nxt[i] = itm
		}
		out[key] = nxt
	default:
		var act interface{}
		act, err = action(LEAF, keys, typ)
		if err != nil {
			err = fmt.Errorf("[%v]%v", key, err)
			break
		}
		out[key] = act
	}
	return
}

func __traverse(
	ifc interface{},
	action func(
		NodeType, // node type
		[]string, // keys
		interface{}, // value
	) (
		interface{},
		error,
	),
	keys ...string,
) (
	out interface{},
	err error,
) {
	switch typ := ifc.(type) {
	case map[string]interface{}:
		var trm interface{}
		trm, err = action(OBJT, keys, ifc)
		if err != nil && err == ShouldStop && trm != nil {
			out = trm
			err = nil
			break
		}
		var nxt map[string]interface{}
		nxt, err = Traverse(typ, action, keys...)
		if err != nil {
			break
		}
		out = nxt
	case []interface{}:
		var itm interface{}
		nxt := make([]interface{}, len(typ))
		for i, f := range typ {
			itm, err = __traverse(f, action, append(keys, strconv.Itoa(i))...)
			if err != nil {
				err = fmt.Errorf("[%v]%v", i, err)
				break
			}
			nxt[i] = itm
		}
		out = nxt
	default:
		var act interface{}
		act, err = action(LEAF, keys, typ)
		if err != nil {
			break
		}
		out = act
	}
	return
}

// ParseLookup parse the given lookup path to the traversal path format.
// The lookup paths are parsed and translated as illistrated by the following examples:
//
//	["tree1", "node1", "node11", "ver"] -> tree1/node1/node11/ver
//	["square[0][1]", "id"] -> square/0/1/id
//	["list[]", "flag"] -> list/-1/flag
func ParseLookup(inp []string) (out []string, err error) {
	var i0, i1, off, idx int
	for _, k := range inp {
		i0 = strings.Index(k, "[")
		i1 = strings.Index(k, "]")
		if i0 > 0 && i1 > i0 {
			out = append(out, k[:i0])

			for {
				if i1 > i0+1 { // e.g. key[999]
					idx, err = strconv.Atoi(k[i0+1 : i1])
					if err != nil {
						err = fmt.Errorf("invalid path \"%v\": %v", k, err)
						return
					}
				} else { // e.g. key[]
					idx = -1
				}
				out = append(out, strconv.Itoa(idx))

				off = i1 + 1
				if off >= len(k) {
					break
				}
				i0 = strings.Index(k[off:], "[")
				i1 = strings.Index(k[off:], "]")
				if i0 < 0 && i1 < 0 {
					if i1 != len(k)-1 {
						err = fmt.Errorf("invalid path format \"%v\"", k)
						return
					}
					break
				} else if !(i0 == 0 && i1 > 0) {
					err = fmt.Errorf("invalid path format \"%v\" (%v %v)", k, i0, i1)
					return
				}
				i0 += off
				i1 += off
			}
		} else if i0 > 0 || i1 > 0 {
			err = fmt.Errorf("invalid path syntax \"%v\" (%v %v)", k, i0, i1)
			return
		} else {
			out = append(out, k)
		}
	}
	return
}

func IsDigit(inp string) bool {
	if inp == "" {
		return false
	}
	for _, chr := range inp {
		if chr < '0' || chr > '9' {
			return false
		}
	}
	return true
}

// Match match path with lookup: -1 - not match; 0 - ontrack; 1 - wildcard match; 2 - absolute match.
// NOTE while the lookup path can have wildcard indices (/-1), path always have absolute indices (0,1,2...) only.
func Match(lookup, path []string) (rst int) {
	wild := false
	lnk := len(lookup)
	cnt := 0
	rst = -1
	for idx, itm := range path {
		if idx >= lnk {
			return 3 // TODO HERE how to handle path longer than lookup
		}
		if IsDigit(itm) {
			if lookup[idx] == "-1" {
				wild = true
				cnt++
				continue
			}
		}
		if itm != lookup[idx] {
			return -1
		}
		cnt++
	}
	if cnt == 0 {
		return -1
	}
	if cnt == lnk {
		if wild {
			return 1
		}
		return 2
	}
	return 0
}
