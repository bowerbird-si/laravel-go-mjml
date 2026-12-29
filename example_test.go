package mjml_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-mjml"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	root, issues, err := mjml.Parse("<mjml><mj-body/></mjml>", mjml.Options{})
	if err != nil {
		panic(err)
	}
	fmt.Println(root.Tag, len(issues))
	// Output: mjml 0
}
