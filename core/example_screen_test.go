package core_test

import (
	"fmt"

	"github.com/mohanraj00/ottam/core"
)

// A library desk screens each chat message before a function gets the text. A card number has the form LIB and four digits. The
// last message has a name, and the screen cannot find a name (I-12).
func ExampleScreen() {
	const rules = `{"mode": "%s", "digits": "5", "permitted": ["2026", "2027"], "identifiers": ["LIB####"]}`
	for _, text := range []string{
		"Can I renew a book in 2027?",
		"My card is 5550-1234",
		"Renew LIB0042 and write to ann@example.org",
		"I am Robin Sample",
	} {
		fmt.Println(text)
		for _, mode := range []string{"refuse", "remove"} {
			if r := core.Screen(fmt.Appendf(nil, rules, mode), []byte(text)); r.Status == "ok" {
				fmt.Printf("  %s: send %q\n", mode, r.Text)
			} else {
				fmt.Printf("  %s: do not send, %s\n", mode, r.Reason)
			}
		}
	}
	// Output:
	// Can I renew a book in 2027?
	//   refuse: send "Can I renew a book in 2027?"
	//   remove: send "Can I renew a book in 2027?"
	// My card is 5550-1234
	//   refuse: do not send, text-has-number
	//   remove: send "My card is [number]"
	// Renew LIB0042 and write to ann@example.org
	//   refuse: do not send, text-has-identifier
	//   remove: send "Renew [identifier] and write to [address]"
	// I am Robin Sample
	//   refuse: send "I am Robin Sample"
	//   remove: send "I am Robin Sample"
}
