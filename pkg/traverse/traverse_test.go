package traverse

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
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
	inp := make(map[string]interface{})
	err := yaml.Unmarshal(getInput(), &inp)
	if err != nil {
		t.Fatal(err)
	}

	cnt := 0
	_, err = Traverse(
		inp,
		func(typ NodeType, path []string, in any) (out any, err error) {
			var sb strings.Builder
			for _, k := range path {
				fmt.Fprintf(&sb, "|%v", k)
			}

			if typ != LEAF {
				t := "..OBJT.."
				if typ == LIST {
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
			if !slices.Contains(verify, out.(string)) {
				t.Fatalf("TestTraverse() %v %v not found", cnt, out)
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

func TestError(t *testing.T) {
	err1 := ShouldStop
	err2 := errors.New("file does not exist")

	if err1 != ShouldStop {
		t.Fatal("should equal...")
	}

	if err2 == ShouldStop {
		t.Fatal("should not equal...")
	}

	fmt.Println("TestError() test passed")
}

// parseKey parse key array (`keys`) for array index
func parseKey(key string) (idx int) {
	ln := len(key)
	if ln < 3 {
		return -3
	}
	if key[0] != '[' || key[ln-1] != ']' || key[1] == '-' {
		return -2
	}
	for i := 1; i < ln-1; i++ {
		if key[i] < '0' || key[i] > '9' {
			return -1
		}
		idx = idx*10 + int(key[i]-'0')
	}
	return idx
}

func ctrlParseKey(key string) int {
	ln := len(key)
	if ln < 3 {
		return -1
	}
	if key[0] != '[' || key[ln-1] != ']' || key[1] == '-' {
		return -1
	}
	idx, err := strconv.Atoi(key[1 : ln-1])
	if err != nil {
		return -1
	}
	return idx
}

var kEYS = []string{"hello", "[0]", "[9]", "137", "[-46]", "[]", "[90]", "[there]", "[2048]", "[3]", "[7]", "41"}

func TestParseKey(t *testing.T) {
	for i := 0; i < 11; i++ {
		idx := parseKey(kEYS[i])
		switch i {
		case 0:
			fallthrough
		case 3:
			fallthrough
		case 4:
			fallthrough
		case 11:
			if idx != -2 {
				t.Fatalf("'%v' is not a valid index with value %v", kEYS[i], idx)
			}
		case 5:
			if idx != -3 {
				t.Fatalf("'%v' is not a valid index with value %v", kEYS[i], idx)
			}
		case 7:
			if idx != -1 {
				t.Fatalf("'%v' is not a valid index with value %v", kEYS[i], idx)
			}
		case 1:
			if idx != 0 {
				t.Fatalf("'%v' should be a valid index instead of %v", kEYS[i], idx)
			}
		case 2:
			if idx != 9 {
				t.Fatalf("'%v' should be a valid index instead of %v", kEYS[i], idx)
			}
		case 6:
			if idx != 90 {
				t.Fatalf("'%v' should be a valid index instead of %v", kEYS[i], idx)
			}
		case 8:
			if idx != 2048 {
				t.Fatalf("'%v' should be a valid index instead of %v", kEYS[i], idx)
			}
		case 9:
			if idx != 3 {
				t.Fatalf("'%v' should be a valid index instead of %v", kEYS[i], idx)
			}
		case 10:
			if idx != 7 {
				t.Fatalf("'%v' should be a valid index instead of %v", kEYS[i], idx)
			}
		}
	}
	fmt.Println("TestParseKey() test passed")
}

func TestParseLookup(t *testing.T) {
	paths := [][]string{
		{"abc", "def[]", "ghi[3]", "jkl[][1]", "mno[2][]", "pqr[1][2][3]", "stu"},
		{"abc", "[4]"}, {"abc", "[]"}, {"abc", "[1]def"},
		{"abc", "def[3]g"}, {"abc", "def[]g"},
		{"abc", "def["}, {"abc", "def]"},
		{"abc", "def[X]"}, {"abc", "def]["},
		{"abc", "def[0]g[3]"}, {"abc", "def[1]["}, {"abc", "def[1]]["},
	}
	for idx, path := range paths {
		rst, err := ParseLookup(path)
		switch idx {
		case 0:
			if err != nil || Match(rst, []string{"abc", "def", "0", "ghi", "3", "jkl", "0", "1", "mno", "2", "0", "pqr", "1", "2", "3", "stu"}) <= 0 {
				t.Fatalf("test failed: %v (%v)", rst, err)
			}
		default:
			if err == nil {
				t.Fatalf("test failed: expecting error parsing %v, got \"%v\"", path, rst)
			}
		}
		if err != nil {
			fmt.Printf("TestParseLookup() - %v\n", err)
		} else {
			fmt.Printf("TestParseLookup() - %v\n", rst)
		}
	}
}

func TestPathMatch(t *testing.T) {
	looks := [][]string{
		{"abc", "def[]", "ghi[3]", "jkl[][1]", "mno[2][]", "pqr[1][2][3]", "stu"},
		{"abc", "def[0]", "ghi[3]", "jkl[1][1]", "mno[2][2]", "pqr[1][2][3]", "stu"},
	}
	paths := [][]string{
		{"abc", "def[0]", "ghi[3]", "jkl[1][1]", "mno[2][2]", "pqr[1][2][3]", "stu"},
		{"abc", "def[0]", "ghi[2]", "jkl[1][1]"},
		{"abc", "def[0]", "ghi[3]", "jkl[1][1]"},
		{"abc", "def[0]", "ghi[3]", "jkl[1][2]"},
		{"abc", "def[0]", "ghi[3]", "jkl[1][1]", "mno[2][2]", "pqr[1][2][3]", "str"},
		{"abc", "def[0]", "ghi[3]", "jkl[1][1]", "mno[2][2]", "pqr[1][2][3]"},
		{"abc", "def[0]", "ghi[3]", "jkl[1][1]", "mno[2][2]", "pqr[1][2][3]", "stu"},
	}
	var idx, mth int
	for i, pt := range paths {
		switch i {
		case 6:
			idx = 1
		default:
			idx = 0
		}
		look, err := ParseLookup(looks[idx])
		if err != nil {
			t.Fatal(err)
		}
		path, err := ParseLookup(pt)
		if err != nil {
			t.Fatal(err)
		}
		mth = Match(look, path)
		switch i {
		case 0:
			if mth != 1 {
				t.Fatalf("expects %v wildcard matching %v", path, look)
			}
		case 1:
			if mth != -1 {
				t.Fatalf("expects %v not matching %v", path, look)
			}
		case 2:
			if mth != 0 {
				t.Fatalf("expects %v is ontrack to match %v", path, look)
			}
		case 3:
			if mth != -1 {
				t.Fatalf("expects %v not matching %v", path, look)
			}
		case 4:
			if mth != -1 {
				t.Fatalf("expects %v not matching %v", path, look)
			}
		case 5:
			if mth != 0 {
				t.Fatalf("expects %v is ontrack to match %v", path, look)
			}
		case 6:
			if mth != 2 {
				t.Fatalf("expects %v exact matching %v", path, look)
			}
		}
	}
}

func BenchmarkParseKey(b *testing.B) {
	b.ResetTimer()
	i := 0
	for b.Loop() {
		parseKey(kEYS[i%11])
		i++
	}
}

func BenchmarkCtrlParseKey(b *testing.B) {
	b.ResetTimer()
	i := 0
	for b.Loop() {
		ctrlParseKey(kEYS[i%11])
		i++
	}
}
