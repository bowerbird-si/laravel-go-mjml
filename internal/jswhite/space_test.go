package jswhite

import (
	"regexp"
	"testing"
)

func TestECMAScriptWhitespace(t *testing.T) {
	re := regexp.MustCompile("^[" + Class + "]$")
	for _, r := range "\t\n\v\f\r \u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff" {
		s := string(r)
		if !Is(r) || !re.MatchString(s) || Trim(s+"x"+s) != "x" || len(Fields("x"+s+"y")) != 2 {
			t.Errorf("missing whitespace %U", r)
		}
	}
	for _, r := range "\u0085\u180e\u200b\u2060" {
		s := string(r)
		if Is(r) || re.MatchString(s) || Trim(s) != s || len(Fields("x"+s+"y")) != 1 {
			t.Errorf("unexpected whitespace %U", r)
		}
	}
}
