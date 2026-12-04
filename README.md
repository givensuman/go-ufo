![go-ufo logo](./assets/logo.svg)

# go-ufo

[![Go Reference](https://pkg.go.dev/badge/github.com/givensuman/go-ufo.svg)](https://pkg.go.dev/github.com/givensuman/go-ufo)

## Installation

```bash
go get github.com/givensuman/go-ufo
```

```go
import "github.com/givensuman/go-ufo"
```

## Usage

The functions aim to behave like their JavaScript originals. If you want idiomatic Go URL handling, use [net/url](https://pkg.go.dev/net/url).

Some examples below leave out the `ufo.` prefix.

### Encoding Utils

#### `Encode(text string) string`

Encodes characters that need to be encoded in the path, search and hash sections of the URL.

#### `Decode(text string) string`

Decodes text, returning the original text if decoding fails.

#### `DecodePath(text string) string`

Decodes path section of the URL, consistent with `EncodePath`.

#### `DecodeQueryKey(text string) string`

Decodes query key, consistent with `EncodeQueryKey`.

#### `DecodeQueryValue(text string) string`

Decodes query value, consistent with `EncodeQueryValue`.

#### `EncodeHash(text string) string`

Encodes characters that need to be encoded in the hash section of the URL.

#### `EncodePath(text string) string`

Encodes characters that need to be encoded in the path section of the URL.

#### `EncodeParam(text string) string`

Encodes characters that need to be encoded in the path section of the URL as a param. Also encodes the slash (`/`) character.

#### `EncodeQueryValue(input string) string`

Encodes characters that need to be encoded for query values in the query section of the URL.

#### `EncodeQueryKey(text string) string`

Encodes characters that need to be encoded for query keys in the query section of the URL and also encodes the `=` character.

#### `EncodeHost(name string) string`

Encodes hostname with punycode encoding, returning the original name if encoding fails.

### Parsing Utils

#### `ParsePath(input string) ParsedPath`

Splits an input string into pathname, search, and hash:

```go
ufo.ParsePath("http://foo.com/foo?test=123#token")
// ParsedPath{ Pathname: "http://foo.com/foo", Search: "?test=123", Hash: "#token" }
```

#### `ParseURL(input string, defaultProto string) ParsedURL`

Parses a URL string into a `ParsedURL`. If the input has no protocol and `defaultProto` is non-empty, it is prepended:

```go
ufo.ParseURL("http://foo.com/foo?test=123#token", "")
// ParsedURL{ Protocol: "http:", Host: "foo.com", Pathname: "/foo", Search: "?test=123", Hash: "#token" }

ufo.ParseURL("foo.com/foo?test=123#token", "")
// ParsedURL{ Pathname: "foo.com/foo", Search: "?test=123", Hash: "#token" }

ufo.ParseURL("foo.com/foo?test=123#token", "https://")
// ParsedURL{ Protocol: "https:", Host: "foo.com", Pathname: "/foo", Search: "?test=123", Hash: "#token" }
```

A URL with no `//` after its protocol, such as `mailto:a@b.com`, has no host. It is marked `Opaque`, so that `.String()` does not add `//`. For `blob:`, `data:`, `javascript:`, and `vbscript:` URLs, everything after the protocol is kept in `Pathname`.

`ParsedURL` implements `fmt.Stringer`, so you can call `.String()` to reconstruct the URL.

#### `ParseAuth(input string) ParsedAuth`

Splits a `username:password` string into its components:

```go
ufo.ParseAuth("user:pass")
// ParsedAuth{ Username: "user", Password: "pass" }
```

#### `ParseHost(input string) ParsedHost`

Splits a `hostname:port` string into its components:

```go
ufo.ParseHost("foo.com:8080")
// ParsedHost{ Hostname: "foo.com", Port: "8080" }
```

#### `ParseFilename(input string, opts ParseFilenameOptions) string`

Returns the last path segment from the URL's pathname. With `opts.Strict = true`, only returns a name that contains a dot (extension):

```go
ufo.ParseFilename("http://example.com/path/to/filename.ext", ParseFilenameOptions{})
// "filename.ext"

ufo.ParseFilename("/path/to/.hidden-file", ParseFilenameOptions{ Strict: true })
// ""
```

### Query Utils

#### `ParseQuery(parametersString string) QueryObject`

Parses and decodes a query string into a `QueryObject`, which is a `map[string][]string`. The leading `?` is optional:

```go
ufo.ParseQuery("?foo=bar&baz=qux")
// QueryObject{ "foo": {"bar"}, "baz": {"qux"} }

ufo.ParseQuery("tags=javascript&tags=web&tags=dev")
// QueryObject{ "tags": {"javascript", "web", "dev"} }
```

`QueryObject` implements `fmt.Stringer`. Its keys are encoded in sorted order, and the values of each key keep their order. This means functions that rewrite a query, such as `WithQuery`, `FilterQuery`, and `NormalizeURL`, also sort its keys.

#### `EncodeQueryItem(key string, values []string) string`

Encodes a key and its values, producing one `key=value` pair per value:

```go
ufo.EncodeQueryItem("message", []string{"Hello World"})
// "message=Hello+World"

ufo.EncodeQueryItem("tags", []string{"javascript", "web", "dev"})
// "tags=javascript&tags=web&tags=dev"
```

### Utils

#### `CleanDoubleSlashes(input string) string`

Removes double slashes from the URL:

```go
CleanDoubleSlashes("//foo//bar//") // "/foo/bar/"

CleanDoubleSlashes("http://example.com/analyze//http://localhost:3000//")
// "http://example.com/analyze/http://localhost:3000/"
```

#### `FilterQuery(input string, callback func(k string, v []string) bool) string`

Filters query params of the URL using a predicate:

```go
FilterQuery("/foo?bar=1&baz=2", func(k string, v []string) bool {
    return k != "bar"
}) // "/foo?baz=2"
```

#### `GetQuery(input string) QueryObject`

Parses and decodes the query object of an input URL into a map:

```go
GetQuery("http://foo.com/foo?test=123&unicode=%E5%A5%BD")
// QueryObject{ "test": {"123"}, "unicode": {"好"} }
```

#### `HasLeadingSlash(input string) bool`

Checks if the input has a leading slash:

```go
HasLeadingSlash("/foo") // true
```

#### `HasProtocol(inputString string, opts *HasProtocolOptions) bool`

Checks if the input has a protocol. Use `opts.AcceptRelative = true` to accept relative URLs, and `opts.Strict = true` for strict RFC 3986 protocol matching:

```go
HasProtocol("https://example.com", nil) // true
HasProtocol("//example.com", nil) // false
HasProtocol("//example.com", &HasProtocolOptions{ AcceptRelative: true }) // true
HasProtocol("data:text/plain", nil) // true
HasProtocol("data:text/plain", &HasProtocolOptions{ Strict: true }) // false
```

#### `HasTrailingSlash(input string, respectQueryAndFragment *RespectQueryAndFragmentOption) bool`

Checks if the input has a trailing slash:

```go
HasTrailingSlash("/foo/", nil) // true
HasTrailingSlash("/foo", nil) // false
HasTrailingSlash("/foo?query=true", RespectQueryAndFragment) // false
HasTrailingSlash("/foo/?query=true", RespectQueryAndFragment) // true
```

#### `IsEmptyURL(url string) bool`

Checks if the input URL is empty or `/`.

#### `IsEqual(a string, b string, opts *IsEqualOptions) bool`

Checks if two paths are equal regardless of encoding, trailing slash, and leading slash differences. Use `opts` for strict comparisons:

```go
IsEqual("/foo", "foo", nil) // true
IsEqual("foo/", "foo", nil) // true
IsEqual("/foo bar", "/foo%20bar", nil) // true

// Strict comparisons
IsEqual("/foo", "foo", &IsEqualOptions{ StrictLeadingSlash: true }) // false
IsEqual("foo/", "foo", &IsEqualOptions{ StrictTrailingSlash: true }) // false
IsEqual("/foo bar", "/foo%20bar", &IsEqualOptions{ StrictEncoding: true }) // false
```

#### `IsNonEmptyURL(url string) bool`

Checks if the input URL is neither empty nor `/`.

#### `IsRelative(inputString string) bool`

Checks if a path starts with `./` or `../`:

```go
IsRelative("./foo") // true
```

#### `IsSamePath(a string, b string) bool`

Checks if two paths are equal. Trailing slash and encoding are normalized before comparison:

```go
IsSamePath("/foo", "/foo/") // true
```

#### `IsScriptProtocol(protocol string) bool`

Checks whether a protocol, or a whole URL, uses `blob:`, `data:`, `javascript:`, or `vbscript:`. Like browsers, it ignores letter case, tabs, newlines, and leading spaces and control characters:

```go
ufo.IsScriptProtocol("javascript:")         // true
ufo.IsScriptProtocol("javascript:alert(1)") // true
ufo.IsScriptProtocol("https://example.com") // false
```

> [!WARNING]
> This is not a complete defense against unsafe URLs. It does not decode percent-encoding or HTML entities. To accept untrusted URLs, allow only the protocols you expect.

#### `JoinRelativeURL(input ...string) string`

Joins multiple URL segments into a single URL, handling relative paths with `./` and `../`:

```go
JoinRelativeURL("/a", "../b", "./c") // "/b/c"
```

#### `JoinURL(base string, input ...string) string`

Joins multiple URL segments into a single URL:

```go
JoinURL("a", "/b", "/c") // "a/b/c"
```

#### `NormalizeURL(input string) string`

Normalizes the encoding of the input URL and sorts its query parameters:

```go
NormalizeURL("test?query=123 123#hash, test")
// "test?query=123%20123#hash,%20test"
```

#### `ResolveURL(base string, inputs ...string) string`

Resolves multiple URL segments into a single URL:

```go
ResolveURL("http://foo.com/foo?test=123#token", "bar", "baz")
// "http://foo.com/foo/bar/baz?test=123#token"
```

#### `WithBase(input string, base string) string`

Ensures the URL or pathname starts with base:

```go
WithBase("/foo/bar", "/foo") // "/foo/bar"
WithBase("/foo/bar", "/baz") // "/baz/foo/bar"
```

#### `WithFragment(input string, hash string) string`

Adds or replaces the fragment section of the URL:

```go
WithFragment("/foo", "bar") // "/foo#bar"
WithFragment("/foo#bar", "baz") // "/foo#baz"
WithFragment("/foo#bar", "") // "/foo"
```

#### `WithHTTP(input string) string`

Adds or replaces the URL protocol with `http://`:

```go
WithHTTP("https://example.com") // "http://example.com"
```

#### `WithHTTPS(input string) string`

Adds or replaces the URL protocol with `https://`:

```go
WithHTTPS("http://example.com") // "https://example.com"
```

#### `WithLeadingSlash(input string) string`

Ensures the URL or pathname has a leading slash:

```go
WithLeadingSlash("foo") // "/foo"
```

#### `WithoutBase(input string, base string) string`

Removes the base from the URL or pathname:

```go
WithoutBase("/foo/bar", "/foo") // "/bar"
```

#### `WithoutFragment(input string) string`

Removes the fragment section from the URL:

```go
WithoutFragment("http://example.com/foo?q=123#bar")
// "http://example.com/foo?q=123"
```

#### `WithoutHost(input string) string`

Removes the host from the URL while preserving everything else:

```go
WithoutHost("http://example.com/foo?q=123#bar")
// "/foo?q=123#bar"
```

#### `WithoutLeadingSlash(input string) string`

Removes the leading slash from the URL or pathname:

```go
WithoutLeadingSlash("/foo") // "foo"
```

#### `WithoutProtocol(input string) string`

Removes the protocol from the input:

```go
WithoutProtocol("http://example.com") // "example.com"
```

#### `WithoutTrailingSlash(input string, respectQueryAndFragment *RespectQueryAndFragmentOption) string`

Removes the trailing slash from the URL or pathname:

```go
WithoutTrailingSlash("/foo/", nil) // "/foo"
WithoutTrailingSlash("/path/?query=true", &RespectQueryAndFragmentOption{ true }) // "/path?query=true"
```

#### `WithProtocol(input string, protocol string) string`

Adds or replaces the protocol of the input URL:

```go
WithProtocol("http://example.com", "ftp://") // "ftp://example.com"
```

#### `WithQuery(input string, query QueryObject) string`

Adds or replaces query params of the URL:

```go
WithQuery("/foo?page=a", QueryObject{ "token": {"secret"} })
// "/foo?page=a&token=secret"
```

#### `WithTrailingSlash(input string, respectQueryAndFragment *RespectQueryAndFragmentOption) string`

Ensures the URL ends with a trailing slash:

```go
WithTrailingSlash("/foo", nil) // "/foo/"
WithTrailingSlash("/path?query=true", &RespectQueryAndFragmentOption{ true }) // "/path/?query=true"
```

## Requirements

Requires Go 1.25 or later.

## Acknowledgement

This was a port of [unjs/ufo](https://unjs.io/packages/ufo) to Go.

## License

[MIT](./LICENSE)
