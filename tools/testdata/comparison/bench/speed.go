// Build the same file against both revisions. Pass varied generator JSONL on stdin.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/bowerbird-si/laravel-go-mjml"
)

func measure(sources []string, options mjml.Options) time.Duration {
	var samples []time.Duration
	for range 6 {
		runtime.GC()
		start := time.Now()
		for _, source := range sources {
			if result, err := mjml.Compile(source, options); err != nil || result.HTML == "" {
				panic(fmt.Sprintf("compile: %v", err))
			}
		}
		samples = append(samples, time.Since(start)/time.Duration(len(sources)))
	}
	slices.Sort(samples[1:])
	return samples[3]
}
func main() {
	runtime.GOMAXPROCS(2)
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 65536), 32<<20)
	varied := map[string][]string{}
	for sc.Scan() {
		var doc struct {
			Source, Mode string
			Valid        bool
		}
		if err := json.Unmarshal(sc.Bytes(), &doc); err != nil {
			panic(err)
		}
		if doc.Valid && len(varied[doc.Mode]) < 300 {
			varied[doc.Mode] = append(varied[doc.Mode], doc.Source)
		}
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	for _, mode := range []string{"default", "beautify", "minify"} {
		if len(varied[mode]) != 300 {
			panic("need 300 valid documents per mode")
		}
		o := mjml.Options{Minify: mode == "minify", Beautify: mode == "beautify", NewID: func() string { return "4444444444444444" }}
		fmt.Println(mode, "varied", measure(varied[mode], o))
		for _, size := range []int{100, 200, 400} {
			source := "<mjml><mj-head><mj-style inline=\"inline\">.item b { color: #141414 }</mj-style></mj-head><mj-body>" + strings.Repeat(`<mj-section><mj-column><mj-text css-class="item">Receipt <b>34</b></mj-text></mj-column></mj-section>`, size) + "</mj-body></mjml>"
			fmt.Println(mode, size, measure([]string{source, source, source}, o))
		}
	}
}
