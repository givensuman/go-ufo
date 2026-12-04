package ufo_test

import (
	"fmt"

	ufo "github.com/givensuman/go-ufo"
)

func ExampleNormalizeURL() {
	fmt.Println(ufo.NormalizeURL("test?query=123 123#hash, test"))
	fmt.Println(ufo.NormalizeURL("http://x.com/foo/bar baz"))
	// Output:
	// test?query=123%20123#hash,%20test
	// http://x.com/foo/bar%20baz
}

func ExampleEncode() {
	fmt.Println(ufo.Encode("/a b/c"))
	fmt.Println(ufo.EncodePath("/a%2Fb/c?d#e"))
	fmt.Println(ufo.EncodeParam("a/b"))
	fmt.Println(ufo.EncodeHash("a/b {c}"))
	fmt.Println(ufo.EncodeQueryValue("a/b c+d"))
	// Output:
	// /a%20b/c
	// /a%2Fb/c%3Fd%23e
	// a%2Fb
	// a/b%20{c}
	// a%2Fb+c%2Bd
}

func ExampleIsScriptProtocol() {
	fmt.Println(ufo.IsScriptProtocol("javascript:alert(1)"))
	fmt.Println(ufo.IsScriptProtocol(" \x01JaVa\tScRiPt:alert(1)"))
	fmt.Println(ufo.IsScriptProtocol("data:"))
	fmt.Println(ufo.IsScriptProtocol("https://example.com/javascript:"))
	fmt.Println(ufo.IsScriptProtocol("javascript"))
	// Output:
	// true
	// true
	// true
	// false
	// false
}

func ExampleWithQuery() {
	fmt.Println(ufo.WithQuery("/foo?page=a&b=2", ufo.QueryObject{"token": {"secret"}, "a": {"1", "0"}}))
	// Output: /foo?a=1&a=0&b=2&page=a&token=secret
}

func ExampleFilterQuery() {
	fmt.Println(ufo.FilterQuery("/foo?bar=1&baz=2", func(k string, _ []string) bool {
		return k != "bar"
	}))
	// Output: /foo?baz=2
}

func ExampleHasTrailingSlash() {
	fmt.Println(ufo.HasTrailingSlash("/foo/", nil))
	fmt.Println(ufo.HasTrailingSlash("/foo", nil))
	fmt.Println(ufo.HasTrailingSlash("/foo?query=true", ufo.RespectQueryAndFragment))
	fmt.Println(ufo.HasTrailingSlash("/foo/?query=true", ufo.RespectQueryAndFragment))
	// Output:
	// true
	// false
	// false
	// true
}

func ExampleWithoutTrailingSlash() {
	fmt.Println(ufo.WithoutTrailingSlash("/foo/", nil))
	fmt.Println(ufo.WithoutTrailingSlash("/foo/?a=1", nil))
	fmt.Println(ufo.WithoutTrailingSlash("/path/?query=true", ufo.RespectQueryAndFragment))
	fmt.Println(ufo.WithTrailingSlash("/path?query=true", ufo.RespectQueryAndFragment))
	fmt.Println(ufo.WithTrailingSlash("/path/?query=true", ufo.RespectQueryAndFragment))
	// Output:
	// /foo
	// /foo/?a=1
	// /path?query=true
	// /path/?query=true
	// /path/?query=true
}

func ExampleWithoutFragment() {
	fmt.Println(ufo.WithoutFragment("http://example.com/foo?q=123#bar"))
	fmt.Println(ufo.WithoutFragment("mailto:a@b.com#x"))
	fmt.Println(ufo.WithoutFragment("data:text/plain,hi"))
	fmt.Println(ufo.WithoutFragment("javascript:alert('#')"))
	fmt.Println(ufo.WithoutFragment("localhost:3000/a#x"))
	fmt.Println(ufo.WithoutFragment("file:///tmp/a#x"))
	fmt.Println(ufo.WithoutFragment("//foo.com/a#x"))
	// Output:
	// http://example.com/foo?q=123
	// mailto:a@b.com
	// data:text/plain,hi
	// javascript:alert('#')
	// localhost:3000/a
	// file:///tmp/a
	// //foo.com/a
}
