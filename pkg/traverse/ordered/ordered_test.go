package ordered

import (
	"fmt"
	"strings"
	"testing"

	"github.com/pangduckwai/sea9go/pkg/traverse"
	"gopkg.in/yaml.v2"
)

func getInput() []byte {
	const str = `tree0:
  node0:
    node00:
      node000:
        id: T000
        value: "value 000"
        amount: 100
      node001:
        id: T001
        value: value 001
        flag: true
list:
- id: L000
  value: value 000
  flag: false
- id: L001
  value: value 001
  extra: null
tree1:
  node1:
  - node10:
      id: T100
      value: value 100
      amount: 100.234
  - node11:
      id: T101
      value: value 101
      ver: 2
  - node12:
      id: T102
      value: null
cube:
- - - 0|0|0
    - 0|0|1
    - 0|0|2
  - - 0|1|0
    - 0|1|1
    - 0|1|2
  - - 0|2|0
    - 0|2|1
    - 0|2|2
- - - 1|0|0
    - 1|0|1
    - 1|0|2
  - - 1|1|0
    - 1|1|1
    - 1|1|2
  - - 1|2|0
    - 1|2|1
    - 1|2|2
- - - 2|0|0
    - 2|0|1
    - 2|0|2
  - - 2|1|0
    - 2|1|1
    - 2|1|2
  - - 2|2|0
    - 2|2|1
    - 2|2|2
square:
- - id: M00
    value: value 000
  - id: M01
    value: value 001
  - id: M02
    value: value 002
- - id: M10
    value: value 003
  - id: M11
    value: value 004
  - id: M12
    value: value 005
- - id: M20
    value: value 006
  - id: M21
    value: value 007
  - id: M22
    value: value 008
`
	return []byte(str)
}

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
	"D{100.234}",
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
}

func TestTraverse(t *testing.T) {
	inp := make([]yaml.MapItem, 0)
	err := yaml.Unmarshal(getInput(), &inp)
	if err != nil {
		t.Fatal(err)
	}

	cnt := 0
	_, err = Traverse(
		inp,
		func(typ traverse.NodeType, path []string, in any) (out any, err error) {
			var sb strings.Builder
			for _, k := range path {
				fmt.Fprintf(&sb, "|%v", k)
			}

			if typ != traverse.LEAF {
				t := "..OBJT.."
				if typ == traverse.LIST {
					t = "..LIST.."
				}
				fmt.Printf("TestTraverse() %-19v %v\n", t, sb.String())
				return
			}

			out = "<null>"
			if in != nil {
				switch typ := in.(type) {
				case bool:
					out = fmt.Sprintf("B{%v}", typ)
				case int:
					out = fmt.Sprintf("I{%v}", typ)
				case int16:
					out = fmt.Sprintf("J{%v}", typ)
				case int32:
					out = fmt.Sprintf("K{%v}", typ)
				case int64:
					out = fmt.Sprintf("L{%v}", typ)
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
			if out != verify[cnt] {
				t.Fatalf("TestTraverse() %v: expects '%v' but was '%v'", cnt, verify[cnt], out)
			}
			cnt++
			fmt.Printf("TestTraverse() %19v %v\n", out, sb.String())
			return
		},
	)
	if err != nil {
		t.Fatal(err)
	}
}
