package goquery

import (
	"regexp"
	"strings"
	"testing"
)

func TestAttrExists(t *testing.T) {
	if val, ok := Doc().Find("a").Attr("href"); !ok {
		t.Error("Expected a value for the href attribute.")
	} else {
		t.Logf("Href of first anchor: %v.", val)
	}
}

func TestQualifiedAttributes(t *testing.T) {
	doc, err := NewDocumentFromReader(strings.NewReader(`<svg><use xlink:href="#old" href="#new"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	use := doc.Find("use")
	if got, ok := use.Attr("xlink:href"); !ok || got != "#old" {
		t.Errorf("xlink:href = %q, %v", got, ok)
	}
	if got, ok := use.Attr("href"); !ok || got != "#new" {
		t.Errorf("href = %q, %v", got, ok)
	}

	use.SetAttr("xlink:href", "#fallback").SetAttr("href", "#current")
	got, err := OuterHtml(use)
	if err != nil {
		t.Fatal(err)
	}
	if want := `<use xlink:href="#fallback" href="#current"></use>`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}

	use.RemoveAttr("href")
	if _, ok := use.Attr("href"); ok {
		t.Error("href still present after removal")
	}
	if got := use.AttrOr("xlink:href", ""); got != "#fallback" {
		t.Errorf("removing href changed xlink:href to %q", got)
	}
	use.RemoveAttr("xlink:href")
	if len(use.Get(0).Attr) != 0 {
		t.Errorf("unexpected attributes: %v", use.Get(0).Attr)
	}
}

func TestQualifiedAttrOutsideSVG(t *testing.T) {
	doc, err := NewDocumentFromReader(strings.NewReader(`<div xlink:href="old"></div>`))
	if err != nil {
		t.Fatal(err)
	}
	// HTML attributes can also contain a literal colon in the key.
	div := doc.Find("div").SetAttr("xlink:href", "new")
	if got, ok := div.Attr("xlink:href"); !ok || got != "new" {
		t.Errorf("xlink:href = %q, %v", got, ok)
	}
}

func TestAttrOr(t *testing.T) {
	if val := Doc().Find("a").AttrOr("fake-attribute", "alternative"); val != "alternative" {
		t.Error("Expected an alternative value for 'fake-attribute' attribute.")
	} else {
		t.Logf("Value returned for not existing attribute: %v.", val)
	}
	if val := Doc().Find("zz").AttrOr("fake-attribute", "alternative"); val != "alternative" {
		t.Error("Expected an alternative value for 'fake-attribute' on an empty selection.")
	} else {
		t.Logf("Value returned for empty selection: %v.", val)
	}
}

func TestAttrNotExist(t *testing.T) {
	if val, ok := Doc().Find("div.row-fluid").Attr("href"); ok {
		t.Errorf("Expected no value for the href attribute, got %v.", val)
	}
}

func TestRemoveAttr(t *testing.T) {
	sel := Doc2Clone().Find("div")

	sel.RemoveAttr("id")

	_, ok := sel.Attr("id")
	if ok {
		t.Error("Expected there to be no id attributes set")
	}
}

func TestRemoveAttrKeepsAttributeOrder(t *testing.T) {
	cases := []struct {
		remove string
		want   string
	}{
		{"id", `<div href="/x" class="c" title="t" data-k="v"></div>`},
		{"href", `<div id="i" class="c" title="t" data-k="v"></div>`},
		{"title", `<div id="i" href="/x" class="c" data-k="v"></div>`},
		{"data-k", `<div id="i" href="/x" class="c" title="t"></div>`},
		{"missing", `<div id="i" href="/x" class="c" title="t" data-k="v"></div>`},
	}
	for _, c := range cases {
		t.Run(c.remove, func(t *testing.T) {
			doc, err := NewDocumentFromReader(strings.NewReader(`<div id="i" href="/x" class="c" title="t" data-k="v"></div>`))
			if err != nil {
				t.Fatal(err)
			}
			sel := doc.Find("div").RemoveAttr(c.remove)
			got, err := OuterHtml(sel)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("RemoveAttr(%q): got %s, want %s", c.remove, got, c.want)
			}
		})
	}
}

func TestRemoveClassKeepsAttributeOrder(t *testing.T) {
	doc, err := NewDocumentFromReader(strings.NewReader(`<p class="x" id="i" title="t" lang="en"></p>`))
	if err != nil {
		t.Fatal(err)
	}
	sel := doc.Find("p")

	sel.RemoveClass("x")
	got, err := OuterHtml(sel)
	if err != nil {
		t.Fatal(err)
	}
	if want := `<p id="i" title="t" lang="en"></p>`; got != want {
		t.Errorf("RemoveClass: got %s, want %s", got, want)
	}
}

func TestSetAttr(t *testing.T) {
	sel := Doc2Clone().Find("#main")

	sel.SetAttr("id", "not-main")

	val, ok := sel.Attr("id")
	if !ok {
		t.Error("Expected an id attribute on main")
	}

	if val != "not-main" {
		t.Errorf("Expected an attribute id to be not-main, got %s", val)
	}
}

func TestSetAttr2(t *testing.T) {
	sel := Doc2Clone().Find("#main")

	sel.SetAttr("foo", "bar")

	val, ok := sel.Attr("foo")
	if !ok {
		t.Error("Expected an 'foo' attribute on main")
	}

	if val != "bar" {
		t.Errorf("Expected an attribute 'foo' to be 'bar', got '%s'", val)
	}
}

func TestText(t *testing.T) {
	txt := Doc().Find("h1").Text()
	if strings.Trim(txt, " \n\r\t") != "Provok.in" {
		t.Errorf("Expected text to be Provok.in, found %s.", txt)
	}
}

func TestText2(t *testing.T) {
	txt := Doc().Find(".hero-unit .container-fluid .row-fluid:nth-child(1)").Text()
	if ok, e := regexp.MatchString(`^\s+Provok\.in\s+Prove your point.\s+$`, txt); !ok || e != nil {
		t.Errorf("Expected text to be Provok.in Prove your point., found %s.", txt)
		if e != nil {
			t.Logf("Error: %s.", e.Error())
		}
	}
}

func TestText3(t *testing.T) {
	txt := Doc().Find(".pvk-gutter").First().Text()
	// There's an &nbsp; character in there...
	if ok, e := regexp.MatchString(`^[\s\x{00A0}]+$`, txt); !ok || e != nil {
		t.Errorf("Expected spaces, found <%v>.", txt)
		if e != nil {
			t.Logf("Error: %s.", e.Error())
		}
	}
}

func TestHtml(t *testing.T) {
	txt, e := Doc().Find("h1").Html()
	if e != nil {
		t.Errorf("Error: %s.", e)
	}

	if ok, e := regexp.MatchString(`^\s*<a href="/">Provok<span class="green">\.</span><span class="red">i</span>n</a>\s*$`, txt); !ok || e != nil {
		t.Errorf("Unexpected HTML content, found %s.", txt)
		if e != nil {
			t.Logf("Error: %s.", e.Error())
		}
	}
}

func TestNbsp(t *testing.T) {
	src := `<p>Some&nbsp;text</p>`
	d, err := NewDocumentFromReader(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	txt := d.Find("p").Text()
	ix := strings.Index(txt, "\u00a0")
	if ix != 4 {
		t.Errorf("Text: expected a non-breaking space at index 4, got %d", ix)
	}

	h, err := d.Find("p").Html()
	if err != nil {
		t.Fatal(err)
	}
	ix = strings.Index(h, "\u00a0")
	if ix != 4 {
		t.Errorf("Html: expected a non-breaking space at index 4, got %d", ix)
	}
}

func TestAddClass(t *testing.T) {
	sel := Doc2Clone().Find("#main")
	sel.AddClass("main main main")

	// Make sure that class was only added once
	if a, ok := sel.Attr("class"); !ok || a != "main" {
		t.Error("Expected #main to have class main")
	}
}

func TestAddClassSimilar(t *testing.T) {
	sel := Doc2Clone().Find("#nf5")
	sel.AddClass("odd")

	assertClass(t, sel, "odd")
	assertClass(t, sel, "odder")
	printSel(t, sel.Parent())
}

func TestAddEmptyClass(t *testing.T) {
	sel := Doc2Clone().Find("#main")
	sel.AddClass("")

	// Make sure that class was only added once
	if a, ok := sel.Attr("class"); ok {
		t.Errorf("Expected #main to not to have a class, have: %s", a)
	}
}

func TestAddClasses(t *testing.T) {
	sel := Doc2Clone().Find("#main")
	sel.AddClass("a b")

	// Make sure that class was only added once
	if !sel.HasClass("a") || !sel.HasClass("b") {
		t.Errorf("#main does not have classes")
	}
}

func TestHasClass(t *testing.T) {
	sel := Doc().Find("div")
	if !sel.HasClass("span12") {
		t.Error("Expected at least one div to have class span12.")
	}
}

func TestHasClassNone(t *testing.T) {
	sel := Doc().Find("h2")
	if sel.HasClass("toto") {
		t.Error("Expected h1 to have no class.")
	}
}

func TestHasClassNotFirst(t *testing.T) {
	sel := Doc().Find(".alert")
	if !sel.HasClass("alert-error") {
		t.Error("Expected .alert to also have class .alert-error.")
	}
}

func TestHasClassSingleClassArgument(t *testing.T) {
	for _, tc := range []struct {
		markup, class string
		want          bool
	}{
		// Surrounding whitespace is ignored.
		{`<div class="a b"></div>`, "a", true},
		{`<div class="a b"></div>`, " b ", true},
		{`<div class="a b"></div>`, "\ta\n", true},
		{"<div class=\"a\tb\"></div>", "\r\fb \t", true},
		{`<div class="a b"></div>`, " z ", false},
		// Empty or whitespace-only arguments never match.
		{`<div class="a  b"></div>`, "", false},
		{`<div class="a  b"></div>`, " ", false},
		{`<div class="a  b"></div>`, " \t\n\r\f", false},
		// More than one class never matches, whatever the separator.
		{`<div class="a b"></div>`, "a b", false},
		{`<div class="a b"></div>`, " a b ", false},
		{"<div class=\"a\tb\"></div>", "a\tb", false},
		{"<div class=\"a\tb\"></div>", "a b", false},
		{`<div class="a b"></div>`, "a\nb", false},
	} {
		doc, err := NewDocumentFromReader(strings.NewReader(tc.markup))
		if err != nil {
			t.Fatal(err)
		}
		if got := doc.Find("div").HasClass(tc.class); got != tc.want {
			t.Errorf("HasClass(%q) = %t for %q, want %t", tc.class, got, tc.markup, tc.want)
		}
	}
}

func TestClassOperationsASCIIWhitespace(t *testing.T) {
	for _, tc := range []struct {
		name, separator string
	}{
		{"space", " "},
		{"tab", "\t"},
		{"line feed", "\n"},
		{"carriage return", "\r"},
		{"form feed", "\f"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			markup := "<div class=\"a" + tc.separator + "b\"></div>"
			for _, op := range []struct {
				name string
				run  func(*Selection)
				want string
			}{
				{"add", func(s *Selection) { s.AddClass("a") }, "a b"},
				{"remove", func(s *Selection) { s.RemoveClass("a") }, "b"},
				{"toggle", func(s *Selection) { s.ToggleClass("a") }, "b"},
			} {
				t.Run(op.name, func(t *testing.T) {
					doc, err := NewDocumentFromReader(strings.NewReader(markup))
					if err != nil {
						t.Fatal(err)
					}
					sel := doc.Find("div")
					for _, class := range []string{"a", "b"} {
						if !sel.HasClass(class) {
							t.Errorf("HasClass(%q) = false for %q", class, markup)
						}
					}
					op.run(sel)
					if got := sel.AttrOr("class", ""); got != op.want {
						t.Errorf("class = %q, want %q", got, op.want)
					}
				})
			}
		})
	}
}

func TestClassOperationsRepeatedFormFeed(t *testing.T) {
	for _, class := range []string{"\fa\fb\f", "a\f\fb", "a\fa\fb"} {
		t.Run(class, func(t *testing.T) {
			for _, toggle := range []bool{false, true} {
				doc, err := NewDocumentFromReader(strings.NewReader("<div class=\"" + class + "\"></div>"))
				if err != nil {
					t.Fatal(err)
				}
				sel := doc.Find("div")
				if toggle {
					sel.ToggleClass("a")
				} else {
					sel.RemoveClass("a")
				}
				if got := sel.AttrOr("class", ""); got != "b" {
					t.Errorf("toggle=%t: class = %q, want %q", toggle, got, "b")
				}
			}
		})
	}
}

func TestRemoveClass(t *testing.T) {
	sel := Doc2Clone().Find("#nf1")
	sel.RemoveClass("one row")

	if !sel.HasClass("even") || sel.HasClass("one") || sel.HasClass("row") {
		classes, _ := sel.Attr("class")
		t.Error("Expected #nf1 to have class even, has ", classes)
	}
}

func TestRemoveClassSimilar(t *testing.T) {
	sel := Doc2Clone().Find("#nf5, #nf6")
	assertLength(t, sel.Nodes, 2)

	sel.RemoveClass("odd")
	assertClass(t, sel.Eq(0), "odder")
	printSel(t, sel)
}

func TestRemoveAllClasses(t *testing.T) {
	sel := Doc2Clone().Find("#nf1")
	sel.RemoveClass()

	if a, ok := sel.Attr("class"); ok {
		t.Error("All classes were not removed, has ", a)
	}

	sel = Doc2Clone().Find("#main")
	sel.RemoveClass()
	if a, ok := sel.Attr("class"); ok {
		t.Error("All classes were not removed, has ", a)
	}
}

func TestToggleClass(t *testing.T) {
	sel := Doc2Clone().Find("#nf1")

	sel.ToggleClass("one")
	if sel.HasClass("one") {
		t.Error("Expected #nf1 to not have class one")
	}

	sel.ToggleClass("one")
	if !sel.HasClass("one") {
		t.Error("Expected #nf1 to have class one")
	}

	sel.ToggleClass("one even row")
	if a, ok := sel.Attr("class"); ok {
		t.Errorf("Expected #nf1 to have no classes, have %q", a)
	}
}

func TestRemoveClassRepeatedInSource(t *testing.T) {
	cases := []struct {
		class    string
		remove   string
		expected string
	}{
		{"a a", "a", ""},
		{"a a a", "a", ""},
		{"a b a", "a", "b"},
		{"a b a b", "a", "b b"},
		{"a b a b", "a b", ""},
		{"a a b", "a", "b"},
		{"b a a", "a", "b"},
	}

	for _, c := range cases {
		doc, err := NewDocumentFromReader(strings.NewReader(`<div id="t" class="` + c.class + `"></div>`))
		if err != nil {
			t.Fatal(err)
		}

		sel := doc.Find("#t")
		sel.RemoveClass(c.remove)

		got, _ := sel.Attr("class")
		if got != c.expected {
			t.Errorf("class=%q RemoveClass(%q): got class %q, want %q", c.class, c.remove, got, c.expected)
		}

		for _, removed := range strings.Fields(c.remove) {
			if sel.HasClass(removed) {
				t.Errorf("class=%q RemoveClass(%q): still has class %q", c.class, c.remove, removed)
			}
		}
	}
}

func TestToggleClassRepeatedInSource(t *testing.T) {
	doc, err := NewDocumentFromReader(strings.NewReader(`<div id="t" class="a a b"></div>`))
	if err != nil {
		t.Fatal(err)
	}

	sel := doc.Find("#t")

	sel.ToggleClass("a")
	if sel.HasClass("a") {
		t.Error("expected #t to not have class a after toggling it off")
	}
	if !sel.HasClass("b") {
		t.Error("expected #t to keep class b")
	}

	sel.ToggleClass("a")
	if !sel.HasClass("a") {
		t.Error("expected #t to have class a after toggling it back on")
	}
}

func TestRemoveClassEmptyArgument(t *testing.T) {
	for _, classes := range [][]string{{""}, {"  "}, {"", "\t\n"}} {
		sel := Doc2Clone().Find("#nf1")
		before, _ := sel.Attr("class")

		sel.RemoveClass(classes...)

		if after, ok := sel.Attr("class"); !ok || after != before {
			t.Errorf("RemoveClass(%q): got class %q (present=%v), want unchanged %q",
				classes, after, ok, before)
		}
	}
}
