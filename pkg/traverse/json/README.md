# sea9go
My golang utilities

## Package `json`
implements json traversal with the `encoding/json/jsontext` interface

### Lookup values under specific json path
To implement lookup values within a given JSON file under specific path
```go
...
// search the last path element which is numeric (i.e. last time entering a LIST structure)
func _latestListPath(path []string) string {
	idx := -1
	for idx = len(path) - 1; idx >= 0; idx-- {
		if traverse.IsDigit(path[idx]) {
			break
		}
	}
	return fmt.Sprintf("%v", path[:idx+1])
}

...
	// NOTE: given the path to lookup as `lookupPaths` in `jsontext.Pointer` format

	var totalCount, totalMatchCount int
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

			isValid := false
			matched := make([]int, 0)
			matchCnt := 0
			for _, look := range lookupPaths {
				mtch := traverse.Match(look, nodePath)
				matched = append(matched, mtch)
				if mtch > 0 {
					matchCnt++
				}
			}

			if isLeaf {
				// NOTE: `out` is decorated below for testing purposes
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
						if mtch < 1 {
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
							isValid, errr = validate(nodeType, nodePath, out, mtch > 0, totalCount, idx, listGroupSeq)
							if errr != nil {
								return
							}
							if !isValid {
								errr = fmt.Errorf("validation failed: %v %v value=%v position=%v lookup=%v (%v)", KIND_MAP[nodeType], nodePath, out, totalCount, idx, mtch)
								return
							}
						}
					}
				}

				totalCount++
			}
			return
		},
	)
	if err != nil {
		return
	}
...
```

NOTE: reference the unit test (`pkg/traverse/json/json_test.go`) for a working test case
