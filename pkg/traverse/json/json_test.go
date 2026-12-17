package json

import (
	"fmt"
	"log"
	"strings"
	"testing"
)

const jSON0 = `{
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
	"list": [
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
				"id": "M000",
				"value": "value 000"
			}, {
				"id": "M001",
				"value": "value 001"
			}, {
				"id": "M002",
				"value": "value 002"
			}
		], [
			{
				"id": "M003",
				"value": "value 003"
			}, {
				"id": "M004",
				"value": "value 004"
			}, {
				"id": "M005",
				"value": "value 005"
			}
		], [
			{
				"id": "M006",
				"value": "value 006"
			}, {
				"id": "M007",
				"value": "value 007"
			}, {
				"id": "M008",
				"value": "value 008"
			}
		]
	]
}`

var eXPECTS0 = []string{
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
	"\"M000\"",
	"\"value 000\"",
	"\"M001\"",
	"\"value 001\"",
	"\"M002\"",
	"\"value 002\"",
	"\"M003\"",
	"\"value 003\"",
	"\"M004\"",
	"\"value 004\"",
	"\"M005\"",
	"\"value 005\"",
	"\"M006\"",
	"\"value 006\"",
	"\"M007\"",
	"\"value 007\"",
	"\"M008\"",
	"\"value 008\"",
}

func TestParse(t *testing.T) {
	cnt := 0
	err := Parse(
		strings.NewReader(jSON0), nil,
		func(
			kind byte, path []string, depth int, inp interface{},
		) (
			out interface{},
			err error,
		) {
			val := "<null>"
			if inp != nil {
				switch typ := inp.(type) {
				case bool:
					val = fmt.Sprintf("B{%v}", typ)
				case int64:
					val = fmt.Sprintf("I{%v}", typ)
				case uint64:
					val = fmt.Sprintf("U{%v}", typ)
				case float32:
					val = fmt.Sprintf("F{%v}", typ)
				case float64:
					val = fmt.Sprintf("D{%v}", typ)
				case string:
					val = fmt.Sprintf("\"%v\"", typ)
				default:
					val = fmt.Sprintf("?{%v}", typ)
				}
			}
			fmt.Printf("%-12v - %12v: %-12v (%v) %v\n", KIND_MAP[byte(kind)], path[len(path)-1], val, depth, path)
			if val != eXPECTS0[cnt] {
				log.Fatalf("expects '%v' but was '%v'", eXPECTS0[cnt], val)
			}
			cnt++
			return
		},
	)
	if err != nil {
		t.Fatal(err)
	}
}
