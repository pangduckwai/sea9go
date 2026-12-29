package json

import (
	"fmt"
	"strings"
	"testing"

	"github.com/pangduckwai/sea9go/pkg/traverse"
)

const jSON = `{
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
						"value": "v100a"
					},
					{
						"key": "k100b",
						"value": "v100b"
					},
					{
						"value": "v100c"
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
						"key": "k101a",
						"value": "v101a"
					},
					{
						"key": "k101b",
						"value": "v101b"
					},
					{
						"key": "k101c",
						"value": "v101c"
					}
				]
			}
		},
		{
			"node20": {
				"id": "L102",
				"payload": [
					{
						"key": "k102a",
						"value": "v102a"
					},
					{
						"value": "v102b"
					}
				]
			}
		}
	]
}`

var eXPECTED = []string{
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
	"\"v100a\"",
	"\"k100b\"",
	"\"v100b\"",
	"\"v100c\"",
	"\"nil\"",
	"\"none\"",
	"\"L101\"",
	"\"k101a\"",
	"\"v101a\"",
	"\"k101b\"",
	"\"v101b\"",
	"\"k101c\"",
	"\"v101c\"",
	"\"L102\"",
	"\"k102a\"",
	"\"v102a\"",
	"\"v102b\"",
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

func _latestListPath(path []string) string {
	idx := -1
	for idx = len(path) - 1; idx >= 0; idx-- {
		if traverse.IsDigit(path[idx]) {
			break
		}
	}
	return fmt.Sprintf("%v", path[:idx+1])
}

func _lookupTest(
	display string,
	lookups [][]string,
	expected int,
	validate func(traverse.NodeType, []string, any, bool, int, int, int) (bool, error),
) (err error) {
	var totalCount, totalMatchCount int

	var lookupPaths [][]string
	var lookupPath []string
	for _, pths := range lookups {
		lookupPath, err = traverse.ParseLookup(pths)
		if err != nil {
			return
		}
		lookupPaths = append(lookupPaths, lookupPath)
	}

	var listGroupSeq int = -1
	var listGroupIdx map[string]int = make(map[string]int)

	err = Traverse(
		strings.NewReader(jSON), nil,
		func(nodeType traverse.NodeType, nodePath []string, nodeValue any) (out any, errr error) {
			var isLeaf bool
			switch nodeType {
			case traverse.OBJT:
				fallthrough
			case traverse.OBJT_END:
				fallthrough
			case traverse.LIST:
				fallthrough
			case traverse.LIST_END:
				isLeaf = false
			default:
				isLeaf = true
			}

			isMatched := false
			matched := make([]byte, 0) // NOTE: using 'byte' here for display purposes
			matchCnt := 0
			for _, look := range lookupPaths {
				mtch := traverse.Match(look, nodePath)
				matched = append(matched, byte(mtch+48))
				if mtch > 0 {
					matchCnt++
				}
			}

			if isLeaf {
				out = "<null>"
				if nodeValue != nil {
					switch typ := nodeValue.(type) {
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

				if lookups == nil || matchCnt > 0 {
					for idx, mtch := range matched {
						if mtch < '1' {
							continue
						}
						if lookups != nil {
							totalMatchCount++

							latest := _latestListPath(nodePath)
							if _, found := listGroupIdx[latest]; !found {
								listGroupIdx[latest] = listGroupSeq
								listGroupSeq++
							}
						}
						if validate != nil {
							isMatched, errr = validate(nodeType, nodePath, out, mtch > '0', totalCount, idx, listGroupSeq)
							if errr != nil {
								return
							}
							if !isMatched {
								errr = fmt.Errorf("validation failed: %v %v value=%v position=%v lookup=%v (%c)", KIND_MAP[nodeType], nodePath, out, totalCount, idx, mtch)
								return
							}
						}
					}
				}
				if display != "" {
					strPaths := fmt.Sprintf("%v", nodePath)
					lstPath := fmt.Sprintf("\"%v\"", nodePath[len(nodePath)-1])
					matchedStr := ""
					if matchCnt > 0 {
						matchedStr = " *** MATCHED ***"
					}
					fmt.Printf("%v %-12v [%3v] [%3v] %-13v %-12v %-35v %c%v\n", display, KIND_MAP[nodeType], totalCount, listGroupSeq, lstPath, out, strPaths, matched, matchedStr)
				}

				totalCount++
			} else {
				if display != "" {
					strPaths := fmt.Sprintf("%v", nodePath)
					lstPath := ""
					if len(nodePath) > 0 {
						lstPath = fmt.Sprintf("\"%v\"", nodePath[len(nodePath)-1])
					}
					fmt.Printf("%v %-12v [%3v] [%3v] %-26v %-35v %c\n", display, KIND_MAP[nodeType], totalCount, listGroupSeq, lstPath, strPaths, matched)
				}
			}
			return
		},
	)
	if err != nil {
		return
	}

	if expected >= 0 && expected != totalMatchCount {
		err = fmt.Errorf("expecting %v matches, got %v", expected, totalMatchCount)
	}
	return
}

func TestTraverse(t *testing.T) {
	err := _lookupTest(
		"", nil, -1,
		func(nodeType traverse.NodeType, nodePath []string, nodeValue any, lookupMatched bool, nodeIdx, lookupIdx, lookupSeq int) (bool, error) {
			var err error
			if fmt.Sprintf("%v", nodeValue) != eXPECTED[nodeIdx] {
				err = fmt.Errorf("expects '%v' but was '%v'", eXPECTED[nodeIdx], nodeValue)
			}
			return true, err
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
		"", lookups, 15,
		func(nodeType traverse.NodeType, nodePath []string, nodeValue any, lookupMatched bool, nodeIdx, lookupIdx, lookupSeq int) (valid bool, err error) {
			if fmt.Sprintf("%v", nodeValue) != eXPECTED[nodeIdx] {
				err = fmt.Errorf("expects '%v' but was '%v'", eXPECTED[nodeIdx], nodeValue)
				return
			}

			if lookupMatched {
				str := fmt.Sprintf("%v", nodeValue)
				switch nodeIdx {
				case 5:
					valid = (lookupIdx == 0) && (lookupSeq == 0) && (str == "B{true}")
				case 6:
					valid = (lookupIdx == 1) && (lookupSeq == 1) && (str == "\"L000\"")
				case 9:
					valid = (lookupIdx == 1) && (lookupSeq == 2) && (str == "\"L001\"")
				case 31:
					valid = (lookupIdx == 3) && (lookupSeq == 3) && (str == "\"1|0|2\"")
				case 38:
					valid = (lookupIdx == 4) && (lookupSeq == 4) && (str == "\"2|0|0\"")
				case 39:
					valid = (lookupIdx == 4) && (lookupSeq == 5) && (str == "\"2|0|1\"")
				case 40:
					valid = (lookupIdx == 4) && (lookupSeq == 6) && (str == "\"2|0|2\"")
				case 66:
					valid = (lookupIdx == 2) && (lookupSeq == 7) && (str == "\"v100a\"")
				case 68:
					valid = (lookupIdx == 2) && (lookupSeq == 8) && (str == "\"v100b\"")
				case 69:
					valid = (lookupIdx == 2) && (lookupSeq == 9) && (str == "\"v100c\"")
				case 74:
					valid = (lookupIdx == 2) && (lookupSeq == 10) && (str == "\"v101a\"")
				case 76:
					valid = (lookupIdx == 2) && (lookupSeq == 11) && (str == "\"v101b\"")
				case 78:
					valid = (lookupIdx == 2) && (lookupSeq == 12) && (str == "\"v101c\"")
				case 81:
					valid = (lookupIdx == 2) && (lookupSeq == 13) && (str == "\"v102a\"")
				case 82:
					valid = (lookupIdx == 2) && (lookupSeq == 14) && (str == "\"v102b\"")
				}
			}

			return
		},
	)
	if err != nil {
		t.Fatal(err)
	}
}

func TestLookup02(t *testing.T) {
	lookups := [][]string{
		{"list1[]", "node20", "payload[]", "key"},
		{"list1[]", "node20", "payload[]", "value"},
	}
	err := _lookupTest(
		"", lookups, 13,
		func(nodeType traverse.NodeType, nodePath []string, nodeValue any, lookupMatch bool, nodeIdx, lookupIdx, lookupSeq int) (valid bool, err error) {
			if fmt.Sprintf("%v", nodeValue) != eXPECTED[nodeIdx] {
				err = fmt.Errorf("expects '%v' but was '%v'", eXPECTED[nodeIdx], nodeValue)
				return
			}

			if lookupMatch {
				str := fmt.Sprintf("%v", nodeValue)
				switch nodeIdx {
				case 66:
					valid = (lookupIdx == 1) && (lookupSeq == 0) && (str == "\"v100a\"")
				case 67:
					valid = (lookupIdx == 0) && (lookupSeq == 1) && (str == "\"k100b\"")
				case 68:
					valid = (lookupIdx == 1) && (lookupSeq == 1) && (str == "\"v100b\"")
				case 69:
					valid = (lookupIdx == 1) && (lookupSeq == 2) && (str == "\"v100c\"")
				case 73:
					valid = (lookupIdx == 0) && (lookupSeq == 3) && (str == "\"k101a\"")
				case 74:
					valid = (lookupIdx == 1) && (lookupSeq == 3) && (str == "\"v101a\"")
				case 75:
					valid = (lookupIdx == 0) && (lookupSeq == 4) && (str == "\"k101b\"")
				case 76:
					valid = (lookupIdx == 1) && (lookupSeq == 4) && (str == "\"v101b\"")
				case 77:
					valid = (lookupIdx == 0) && (lookupSeq == 5) && (str == "\"k101c\"")
				case 78:
					valid = (lookupIdx == 1) && (lookupSeq == 5) && (str == "\"v101c\"")
				case 80:
					valid = (lookupIdx == 0) && (lookupSeq == 6) && (str == "\"k102a\"")
				case 81:
					valid = (lookupIdx == 1) && (lookupSeq == 6) && (str == "\"v102a\"")
				case 82:
					valid = (lookupIdx == 1) && (lookupSeq == 7) && (str == "\"v102b\"")
				}
			}

			return
		},
	)
	if err != nil {
		t.Fatal(err)
	}
}

func TestLookup03(t *testing.T) {
	lookups := [][]string{
		{"list1[0]", "node20", "payload[]", "key"},
		{"list1[0]", "node20", "payload[]", "value"},
		{"list1[2]", "node20", "payload[]", "key"},
		{"list1[2]", "node20", "payload[]", "value"},
	}
	err := _lookupTest(
		"", lookups, 10,
		func(nodeType traverse.NodeType, nodePath []string, nodeValue any, lookupMatch bool, nodeIdx, lookupIdx, lookupSeq int) (valid bool, err error) {
			if fmt.Sprintf("%v", nodeValue) != eXPECTED[nodeIdx] {
				err = fmt.Errorf("expects '%v' but was '%v'", eXPECTED[nodeIdx], nodeValue)
				return
			}

			if lookupMatch {
				str := fmt.Sprintf("%v", nodeValue)
				switch nodeIdx {
				case 66:
					valid = (lookupIdx == 1) && (lookupSeq == 0) && (str == "\"v100a\"")
				case 67:
					valid = (lookupIdx == 0) && (lookupSeq == 1) && (str == "\"k100b\"")
				case 68:
					valid = (lookupIdx == 1) && (lookupSeq == 1) && (str == "\"v100b\"")
				case 69:
					valid = (lookupIdx == 1) && (lookupSeq == 2) && (str == "\"v100c\"")
				case 73:
					valid = (lookupIdx == 2) && (lookupSeq == 3) && (str == "\"k101a\"")
				case 74:
					valid = (lookupIdx == 3) && (lookupSeq == 3) && (str == "\"v101a\"")
				case 75:
					valid = (lookupIdx == 2) && (lookupSeq == 4) && (str == "\"k101b\"")
				case 76:
					valid = (lookupIdx == 3) && (lookupSeq == 4) && (str == "\"v101b\"")
				case 77:
					valid = (lookupIdx == 2) && (lookupSeq == 5) && (str == "\"k101c\"")
				case 78:
					valid = (lookupIdx == 3) && (lookupSeq == 5) && (str == "\"v101c\"")
				}
			}

			return
		},
	)
	if err != nil {
		t.Fatal(err)
	}
}
