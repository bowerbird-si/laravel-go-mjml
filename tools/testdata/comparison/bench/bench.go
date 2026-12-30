package main

import (
	"fmt"
	"github.com/bowerbird-si/laravel-go-mjml"
	"os"
	"time"
)

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	s := string(data)
	iterations := 1000
	if len(os.Args) > 2 {
		iterations = 10
	}
	for range 4 {
		start := time.Now()
		n := 0
		for range iterations {
			r, err := mjml.Compile(s, mjml.Options{})
			if err != nil {
				panic(err)
			}
			n += len(r.HTML)
		}
		fmt.Println("go", time.Since(start).Microseconds(), "us", n)
	}
}
