package html

import (
	"strings"
	"testing"

	gohtml "golang.org/x/net/html"
)

func TestElementHelpers(t *testing.T) {
	doc, err := gohtml.Parse(strings.NewReader(`<html><head><script></script><script></script></head><body><div><script></script></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	root, err := getHtmlFromPageHtml(doc)
	if err != nil {
		t.Fatal(err)
	}
	head, err := GetHeadHTML(root)
	if err != nil {
		t.Fatal(err)
	}
	body, err := GetBodyHTML(root)
	if err != nil {
		t.Fatal(err)
	}
	scripts := GetAllElementsOfType("script", head)
	if len(scripts) != 2 || GetFirstElementOfType("script", head) != scripts[0] {
		t.Fatalf("unexpected scripts: %v", scripts)
	}
	if got := GetAllElementsOfType("script", body); len(got) != 0 {
		t.Fatalf("nested elements must not be returned: %v", got)
	}
	if _, err := GetHeadHTML(body); err == nil {
		t.Fatal("expected missing head error")
	}
	if _, err := GetBodyHTML(head); err == nil {
		t.Fatal("expected missing body error")
	}
	if _, err := getHtmlFromPageHtml(head); err == nil {
		t.Fatal("expected missing html error")
	}
}
