package mjml_test

import (
	"fmt"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	result, err := mjml.Compile(`<mjml><mj-body><mj-section><mj-column>
        <mj-text>Payment received</mj-text>
    </mj-column></mj-section></mj-body></mjml>`, mjml.Options{ValidationLevel: "strict"})
	if err != nil {
		panic(err)
	}
	fmt.Println(strings.Contains(result.HTML, "Payment received"), len(result.Issues))
	// Output: true 0
}
