# sea9go
My golang utilities

## Packages
### `errs`
an error type with the boolean property 'fatal' to indicate the severity, also supports multiple errors under 1 instance.

### `http`/`client`
a convinent wrapper of `http.Client`, with support of specifying TLS server certificates and/or mTLS certificates when creating clients.

### `http`/`server`
a wrapper of `http.Server` with start/stop/timeout handling.

### `inout`
implements reading from and writing to streams with the following features:
- buffered read from `io.Reader`
- stackable encoding/decoding filters

### `inout`/`line`
read lines from `io.Reader`.

### `inout`/`prompt`
read user input from `stdin`.

### `logger`
- implements reusable loggers with prefix and labels,
- a fast utility for determining number of digits of integers (reference: [github.com/doloopwhile/go-fastlog](https://pkg.go.dev/github.com/doloopwhile/go-fastlog)).

### `logger`/`metric`
implements conversion of integer values to decimal values with metric suffix (reference: [github.com/bmkessler/fastdiv](https://pkg.go.dev/github.com/bmkessler/fastdiv)).

### `rand`
a wrapper of fast pseudo random values generation from [github.com/bytedance/gopkg/lang/fastrand](https://pkg.go.dev/github.com/bytedance/gopkg/lang/fastrand).

### `strings`/`match`
an utility to lookup from a given slice the best match(es) of a given input.

### `traverse`
implements traversal of `map[string]any` structures (e.g. from `json`/`yaml`).

### `json`
implements json traversal with the `encoding/json/jsontext` interface

### `traverse`/`ordered`
implements traversal of `[]yaml.MapItem` structures from yaml while keeping items order of the file.

---

## Changelog
### v0.1.0
- First pre-release version

### v0.2.1
- Add http client and server

### v0.2.2
- Add read line

### v0.2.3
- Refactor package `io`

### v0.2.4
- Add package `errors`

### v0.3.0
- Add package `strings/match`
- Rename package `io`

### v0.3.1
- Add server name to `http/server`

### v0.3.2
- Improve the http client wrapper `http/client`

### v0.4.7
- Allow `http/server` to have no idle time
- Change package name `errors` to `errs`
- Add wrapping of '*Err' with labels
- Change behaviour of `errs.Append()` to align with the package's underlying logic
- Improve returns of `errs.Error()` for multi-items errors
- Fix bug of multi-items errors with `errs.Wrap()`
- Remove intra-dependencies within `sea9go`

### v0.5.2
- Improve capability of YAML traversal
- Remove dead code from `inout`
- Fix func signature of `http/client`
- Add log formatter for `map[string]any`
- Add log formatter for `map[string][]string`
