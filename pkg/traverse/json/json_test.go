package json

import (
	"fmt"
	"strings"
	"testing"

	"github.com/pangduckwai/sea9go/pkg/traverse"
)

const input = `{
	"tree0": {
		"node0": {
			"node00": {
				"node000": {
					"id": "T000",
					"value": "value 000",
					"amount": 100
				},
				"node001": {
					"id": "T001",
					"value": "value 001",
					"flag": true
				}
			}
		}
	},
	"list0": [
		{
			"id": "L000",
			"value": "value 000",
			"flag": false
		}, {
			"id": "L001",
			"value": "value 001",
			"extra": null
		}
	],
	"tree1": {
		"node1": {
			"node10": {
				"id": "T100",
				"value": "value 100",
				"amount": 100.234
			},
			"node11": {
				"id": "T101",
				"value": "value 101",
				"ver": 2
			},
			"node12": {
				"id": "T102",
				"value": null
			}
		}
	},
	"cube": [
		[
			[
				"0|0|0",
				"0|0|1",
				"0|0|2"
			],[
				"0|1|0",
				"0|1|1",
				"0|1|2"
			],[
				"0|2|0",
				"0|2|1",
				"0|2|2"
			]
		],
		[
			[
				"1|0|0",
				"1|0|1",
				"1|0|2"
			],[
				"1|1|0",
				"1|1|1",
				"1|1|2"
			],[
				"1|2|0",
				"1|2|1",
				"1|2|2"
			]
		],
		[
			[
				"2|0|0",
				"2|0|1",
				"2|0|2"
			],[
				"2|1|0",
				"2|1|1",
				"2|1|2"
			],[
				"2|2|0",
				"2|2|1",
				"2|2|2"
			]
		]
	],
	"square": [
		[
			{
				"id": "M00",
				"value": "value 000"
			}, {
				"id": "M01",
				"value": "value 001"
			}, {
				"id": "M02",
				"value": "value 002"
			}
		], [
			{
				"id": "M10",
				"value": "value 003"
			}, {
				"id": "M11",
				"value": "value 004"
			}, {
				"id": "M12",
				"value": "value 005"
			}
		], [
			{
				"id": "M20",
				"value": "value 006"
			}, {
				"id": "M21",
				"value": "value 007"
			}, {
				"id": "M22",
				"value": "value 008"
			}
		]
	],
	"list1": [
		{
			"node20": {
				"id": "L100",
				"payload": [
					{
						"value": "L100a"
					},
					{
						"value": "L100b"
					},
					{
						"value": "L100c"
					}
				]
			},
			"node21": {
				"msg": "nil"
			}
		},
		{
			"node20": {
				"msg": "none"
			}
		},
		{
			"node20": {
				"id": "L101",
				"payload": [
					{
						"value": "L101a"
					},
					{
						"value": "L101b"
					},
					{
						"value": "L101c"
					}
				]
			}
		},
		{
			"node20": {
				"id": "L102",
				"payload": [
					{
						"value": "L102a"
					},
					{
						"value": "L102b"
					}
				]
			}
		}
	]
}`

var verify = []string{
	"\"T000\"",
	"\"value 000\"",
	"I{100}",
	"\"T001\"",
	"\"value 001\"",
	"B{true}",
	"\"L000\"",
	"\"value 000\"",
	"B{false}",
	"\"L001\"",
	"\"value 001\"",
	"<null>",
	"\"T100\"",
	"\"value 100\"",
	"F{100.234}",
	"\"T101\"",
	"\"value 101\"",
	"I{2}",
	"\"T102\"",
	"<null>",
	"\"0|0|0\"",
	"\"0|0|1\"",
	"\"0|0|2\"",
	"\"0|1|0\"",
	"\"0|1|1\"",
	"\"0|1|2\"",
	"\"0|2|0\"",
	"\"0|2|1\"",
	"\"0|2|2\"",
	"\"1|0|0\"",
	"\"1|0|1\"",
	"\"1|0|2\"",
	"\"1|1|0\"",
	"\"1|1|1\"",
	"\"1|1|2\"",
	"\"1|2|0\"",
	"\"1|2|1\"",
	"\"1|2|2\"",
	"\"2|0|0\"",
	"\"2|0|1\"",
	"\"2|0|2\"",
	"\"2|1|0\"",
	"\"2|1|1\"",
	"\"2|1|2\"",
	"\"2|2|0\"",
	"\"2|2|1\"",
	"\"2|2|2\"",
	"\"M00\"",
	"\"value 000\"",
	"\"M01\"",
	"\"value 001\"",
	"\"M02\"",
	"\"value 002\"",
	"\"M10\"",
	"\"value 003\"",
	"\"M11\"",
	"\"value 004\"",
	"\"M12\"",
	"\"value 005\"",
	"\"M20\"",
	"\"value 006\"",
	"\"M21\"",
	"\"value 007\"",
	"\"M22\"",
	"\"value 008\"",
	"\"L100\"",
	"\"L100a\"",
	"\"L100b\"",
	"\"L100c\"",
	"\"nil\"",
	"\"none\"",
	"\"L101\"",
	"\"L101a\"",
	"\"L101b\"",
	"\"L101c\"",
	"\"L102\"",
	"\"L102a\"",
	"\"L102b\"",
}

var KIND_MAP = map[traverse.NodeType]string{
	traverse.OBJT:     "START_OBJECT",
	traverse.OBJT_END: "ENDED_OBJECT",
	traverse.LIST:     "START_ARRAY",
	traverse.LIST_END: "ENDED_ARRAY",
	traverse.STRING:   "VALUE_STRING",
	traverse.BOOL:     "VALUE_BOOL",
	traverse.NUMERIC:  "VALUE_NUMBER",
	traverse.NULL:     "VALUE_NULL",
}

func _lookupTest(
	display string,
	lookups [][]string,
	expected int,
	validate func(traverse.NodeType, []string, any, int, int) (bool, error),
) (err error) {
	var count, matchCount int

	var lookupPaths [][]string
	var lookupPath []string
	for _, pths := range lookups {
		lookupPath, err = traverse.ParseLookup(pths)
		if err != nil {
			return
		}
		lookupPaths = append(lookupPaths, lookupPath)
	}

	err = Traverse(
		strings.NewReader(input), nil,
		func(typ traverse.NodeType, path []string, in any) (out any, errr error) {
			out = "<null>"
			if in != nil {
				switch typ := in.(type) {
				case bool:
					out = fmt.Sprintf("B{%v}", typ)
				case int64:
					out = fmt.Sprintf("I{%v}", typ)
				case uint64:
					out = fmt.Sprintf("U{%v}", typ)
				case float32:
					out = fmt.Sprintf("F{%v}", typ)
				case float64:
					out = fmt.Sprintf("D{%v}", typ)
				case string:
					out = fmt.Sprintf("\"%v\"", typ)
				default:
					out = fmt.Sprintf("?{%v}", typ)
				}
			}

			matched := false
			for idx, look := range lookupPaths {
				if traverse.Match(look, path) > 0 {
					if validate != nil {
						matched, errr = validate(typ, path, out, count, idx)
					}
					if errr != nil {
						return
					}
					matchCount++
				}
			}

			if lookups == nil && validate != nil {
				matched, errr = validate(typ, path, out, count, -1)
				if errr != nil {
					return
				}
			}

			if display != "" {
				found := ""
				if matched {
					found = " *** MATCHED ***"
				}
				fmt.Printf("%v %-12v - %12v: %-12v %v%v\n", display, KIND_MAP[typ], path[len(path)-1], out, path, found)
			}
			count++
			return
		},
	)
	if err != nil {
		return
	}

	if expected >= 0 && expected != matchCount {
		err = fmt.Errorf("expecting %v matches, got %v", expected, matchCount)
	}
	return
}

func TestTraverse(t *testing.T) {
	err := _lookupTest(
		"", nil, -1,
		func(typ traverse.NodeType, path []string, val any, cnt, idx int) (bool, error) {
			var errr error
			if fmt.Sprintf("%v", val) != verify[cnt] {
				errr = fmt.Errorf("expects '%v' but was '%v'", verify[cnt], val)
			}
			return true, errr
		},
	)
	if err != nil {
		t.Fatal(err)
	}
}

func TestLookup01(t *testing.T) {
	lookups := [][]string{
		{"tree0", "node0", "node00", "node001", "flag"},
		{"list0[]", "id"},
		{"list1[]", "node20", "payload[]", "value"},
		{"cube[1][0][2]"},
		{"cube[2][0][]"},
	}
	err := _lookupTest(
		"TestLookup01()", lookups, 15,
		func(typ traverse.NodeType, path []string, val any, cnt, idx int) (matched bool, errr error) {
			var look, curr []string
			if fmt.Sprintf("%v", val) != verify[cnt] {
				errr = fmt.Errorf("expects '%v' but was '%v'", verify[cnt], val)
				return
			}
			look, errr = traverse.ParseLookup(lookups[idx])
			if errr != nil {
				return
			}
			curr, errr = traverse.ParseLookup(path)
			if errr != nil {
				return
			}
			switch traverse.Match(look, curr) {
			case 1:
				fallthrough
			case 2:
				matched = true
			}
			return
		},
	)
	if err != nil {
		t.Fatal(err)
	}
}
