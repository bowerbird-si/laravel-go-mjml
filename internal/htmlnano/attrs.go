// Adapted from the htmlnano 3.3.1 attribute modules (MIT). See NOTICE.

package htmlnano

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
	"golang.org/x/net/html"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

//go:embed tables.json
var definitions []byte

type restriction map[string][]string

func (r restriction) applies(key, tag string) bool {
	tags, ok := r[key]
	return ok && (len(tags) == 0 || slices.Contains(tags, tag))
}

var tables struct {
	SVGAttrs                                                                                     []string
	ColorsNames, ColorsShortNames                                                                map[string]string
	CaseInsensitiveAttributes, SafeToRemoveAttrs, AttributesWithLists, AttributesWithSingleValue restriction
	HTMLBooleanAttributes                                                                        []string
	InvalidValueDefault                                                                          map[string]struct {
		Tag, Valid []string
		Default    string
	}
}

func init() {
	if err := json.Unmarshal(definitions, &tables); err != nil {
		panic(err)
	}
}

var sorters = sync.Pool{New: func() any { return collate.New(language.English) }}

func sortList(s string) string {
	fields := jswhite.Fields(s)
	if len(fields) < 2 {
		return s
	}
	sorter := sorters.Get().(*collate.Collator)
	slices.SortStableFunc(fields, sorter.CompareString)
	sorters.Put(sorter)
	return strings.Join(fields, " ")
}
func unique(s string, fold bool) string {
	fields := jswhite.Fields(s)
	seen := map[string]bool{}
	keep := fields[:0]
	for _, v := range fields {
		k := v
		if fold {
			k = strings.ToLower(v)
		}
		if !seen[k] {
			seen[k] = true
			keep = append(keep, v)
		}
	}
	return strings.Join(keep, " ")
}

var refreshTime = regexp.MustCompile(`^[\t\n\f\r ]*([0-9]+)[0-9.]*[\t\n\f\r ]*([;,]?)[\t\n\f\r ]*`)
var urlPrefix = regexp.MustCompile(`(?i)^url[\t\n\f\r ]*=[\t\n\f\r ]*`)

func refresh(s string) string {
	m := refreshTime.FindStringSubmatch(s)
	if m == nil {
		return s
	}
	url := s[len(m[0]):]
	if url == "" {
		return m[1]
	}
	if m[2] == "" {
		return s
	}
	prefix := urlPrefix.FindString(url)
	url = url[len(prefix):]
	if url == "" {
		return m[1]
	}
	if url[0] == '"' || url[0] == '\'' {
		if prefix == "" {
			return s
		}
		if end := strings.IndexByte(url[1:], url[0]); end >= 0 {
			if end == 0 {
				return m[1]
			}
			url = url[:end+2]
		}
		if len(url) == 1 {
			return m[1]
		}
		return m[1] + m[2] + " URL=" + url
	}
	return m[1] + m[2] + " " + jswhite.Trim(url)
}
func attrs(n *html.Node, empty bool) {
	tag := strings.ToLower(n.Data)
	seen := map[string]int{}
	out := n.Attr[:0]
	for _, a := range n.Attr {
		k := strings.ToLower(a.Key)
		a.Key = k
		if i, ok := seen[k]; ok {
			out[i] = a
			continue
		}
		seen[k] = len(out)
		out = append(out, a)
	}
	n.Attr = out
	isRefresh := tag == "meta" && strings.EqualFold(jswhite.Trim(attr(n, "http-equiv")), "refresh")
	out = n.Attr[:0]
	for _, a := range n.Attr {
		k, v := a.Key, a.Val
		invalid, ok := tables.InvalidValueDefault[k]
		applies := ok && (len(invalid.Tag) == 0 || slices.Contains(invalid.Tag, n.Data))
		if applies || tables.CaseInsensitiveAttributes.applies(k, n.Data) {
			v = strings.ToLower(jswhite.Trim(v))
		}
		if applies && !slices.Contains(invalid.Valid, v) {
			v = invalid.Default
		}
		event := len(k) >= 5 && strings.HasPrefix(k, "on")
		if empty && (event || tables.SafeToRemoveAttrs.applies(k, tag)) && jswhite.Trim(v) == "" {
			continue
		}
		if tables.AttributesWithLists.applies(k, tag) {
			v = unique(v, k == "rel" || k == "sandbox" || k == "dropzone" || k == "sizes")
		} else if event || tables.AttributesWithSingleValue.applies(k, tag) {
			v = jswhite.Trim(v)
		}
		if k == "content" && isRefresh {
			v = refresh(v)
		}
		if !(k == "visible" && strings.HasPrefix(tag, "a-")) && (slices.Contains(tables.HTMLBooleanAttributes, k) || v == "" || k == "crossorigin" && strings.EqualFold(v, "anonymous") || k == "preload" && (tag == "audio" || tag == "video") && strings.EqualFold(v, "auto")) {
			v = ""
			a.Namespace = "boolean"
		}
		a.Val = v
		out = append(out, a)
	}
	n.Attr = out
}
