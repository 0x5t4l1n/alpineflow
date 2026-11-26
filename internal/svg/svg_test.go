package svg

import "testing"

func TestValidate(t *testing.T) {
	ok := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><defs><linearGradient id="a"/></defs><rect fill="url(#a)"/><use href="#a"/></svg>`
	if err := Validate([]byte(ok)); err != nil {
		t.Fatal(err)
	}
	bad := map[string]string{
		"script":   `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"><script/></svg>`,
		"dup id":   `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"><g id="a"/><g id="a"/></svg>`,
		"dangling": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"><use href="#nope"/></svg>`,
		"external": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"><use href="x.svg#a"/></svg>`,
		"image":    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"><image/></svg>`,
		"viewBox":  `<svg xmlns="http://www.w3.org/2000/svg"></svg>`,
		"broken":   `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"><g></svg>`,
		"onload":   `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1" onload="x()"/>`,
	}
	for name, doc := range bad {
		if Validate([]byte(doc)) == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestRNGStable(t *testing.T) {
	a, b := NewRNG(1), NewRNG(1)
	for i := 0; i < 100; i++ {
		if a.U64() != b.U64() {
			t.Fatal("rng not deterministic")
		}
	}
	if NewRNG(1).U64() == NewRNG(2).U64() {
		t.Fatal("seeds collide")
	}
}

func TestFormat(t *testing.T) {
	if F(1.0) != "1" || F(-0.04) != "0" || F(2.56) != "2.6" || I(2.5) != "3" {
		t.Fatalf("formatting: %s %s %s %s", F(1.0), F(-0.04), F(2.56), I(2.5))
	}
}

func TestMix(t *testing.T) {
	if Mix("#000000", "#ffffff", 0.5) != "#808080" {
		t.Fatal(Mix("#000000", "#ffffff", 0.5))
	}
}
