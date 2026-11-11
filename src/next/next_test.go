package next

import (
	"reflect"
	"strings"
	"testing"

	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/flags"
	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/next/types"
	gohtml "golang.org/x/net/html"
)

func parseElement(t *testing.T, markup, tag string) *gohtml.Node {
	t.Helper()
	doc, err := gohtml.Parse(strings.NewReader(markup))
	if err != nil {
		t.Fatal(err)
	}
	var find func(*gohtml.Node) *gohtml.Node
	find = func(n *gohtml.Node) *gohtml.Node {
		if n.Type == gohtml.ElementNode && n.Data == tag {
			return n
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			if found := find(child); found != nil {
				return found
			}
		}
		return nil
	}
	if node := find(doc); node != nil {
		return node
	}
	t.Fatalf("no %s element", tag)
	return nil
}

func TestGetNextData(t *testing.T) {
	old := *flags.BuildIdOverride
	t.Cleanup(func() { *flags.BuildIdOverride = old })
	for _, tc := range []struct {
		name, markup, override, build, prefix string
		wantErr                               bool
	}{
		{"nested", `<body><div><script id="__NEXT_DATA__">{"buildId":"b","assetPrefix":"https://cdn"}</script></div></body>`, "", "b", "https://cdn", false},
		{"override", `<body><script id="__NEXT_DATA__">{"buildId":"b"}</script></body>`, "override", "override", "", false},
		{"missing", `<body><script id="other">{}</script></body>`, "", "", "", true},
		{"empty", `<body><script id="__NEXT_DATA__"></script></body>`, "", "", "", true},
		{"malformed", `<body><script id="__NEXT_DATA__">{bad}</script></body>`, "", "", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			*flags.BuildIdOverride = tc.override
			got, err := getNextData(parseElement(t, tc.markup, "body"))
			if (err != nil) != tc.wantErr {
				t.Fatalf("data = %v, error = %v", got, err)
			}
			if !tc.wantErr && (got.BuildId != tc.build || got.AssetPrefix != tc.prefix) {
				t.Fatalf("unexpected data: %+v", got)
			}
		})
	}
}

func TestGetAllNextAssetUrls(t *testing.T) {
	oldURL, oldOverride := *flags.Url, *flags.AssetPrefixOverride
	t.Cleanup(func() { *flags.Url, *flags.AssetPrefixOverride = oldURL, oldOverride })
	*flags.Url = "https://example.com"
	for _, tc := range []struct {
		name, markup, prefix, override string
		want                           []string
		wantErr                        bool
	}{
		{"local", `<head><script src="/_next/a.js"></script><script src="/other.js"></script><script src="/_next/_buildManifest.js"></script><link href="/_next/a.css"></head>`, "", "", []string{"https://example.com/_next/a.js", "https://example.com/_next/a.css"}, false},
		{"override", `<head><script src="https://cdn/_next/a.js"></script><link href="https://cdn/_next/a.css"></head>`, "https://cdn", "https://mirror", []string{"https://mirror/_next/a.js", "https://mirror/_next/a.css"}, false},
		{"no scripts", `<head><link href="/_next/a.css"></head>`, "", "", nil, true},
		{"no matching assets", `<head><script src="/other.js"></script></head>`, "", "", nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			*flags.AssetPrefixOverride = tc.override
			got, err := getAllNextAssetUrls(tc.prefix, parseElement(t, tc.markup, "head"))
			if (err != nil) != tc.wantErr || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, %v; want %v, error %v", got, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestUniqueAssetsAndContentTypes(t *testing.T) {
	got, err := getAllUniqueAssets([]string{"b", "a"}, []*types.NextPageData{{AssetUrls: []string{"c", "a"}}})
	if err != nil || !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Fatalf("got %v, %v", got, err)
	}
	for _, tc := range []struct {
		contentType string
		want        bool
	}{
		{"text/javascript; charset=utf-8", true}, {"application/javascript", true},
		{"text/css", true}, {"application/json", true}, {"text/html", false}, {"", false},
	} {
		t.Run(tc.contentType, func(t *testing.T) {
			if got := isValidChunkDataType(tc.contentType); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestBuildManifestUrl(t *testing.T) {
	oldURL, oldOverride := *flags.Url, *flags.AssetPrefixOverride
	t.Cleanup(func() { *flags.Url, *flags.AssetPrefixOverride = oldURL, oldOverride })
	*flags.Url, *flags.AssetPrefixOverride = "https://example.com", ""
	data := &types.NextData{BuildId: "build", AssetPrefix: "https://cdn/assets/"}
	got, err := buildManifestUrl(data)
	if err != nil || got != "https://cdn/assets/_next/static/build/_buildManifest.js" {
		t.Fatalf("got %q, %v", got, err)
	}
	*flags.AssetPrefixOverride = "https://mirror"
	got, err = buildManifestUrl(data)
	if err != nil || got != "https://mirror/_next/static/build/_buildManifest.js" {
		t.Fatalf("override: got %q, %v", got, err)
	}
}
