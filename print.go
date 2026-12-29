package internetdatahttp

import (
	"fmt"
	"net/http"

	"github.com/internetdata/sdk-go/v3/middleware"
)

// Format prints the options with APIKey, and a user and password in BaseURL,
// hidden, as middleware.Options prints itself, and OnBlocked and OnError beside
// them. fmt cannot call it through an unexported field, so a struct holding
// Options in one still prints them whole.
func (o Options) Format(state fmt.State, verb rune) {
	// Named fields: a type made from Options itself would keep the embedded
	// Format, which prints the embedded options alone.
	type options struct {
		Options   middleware.Options[*http.Request]
		OnBlocked func(w http.ResponseWriter, r *http.Request, lookup *middleware.Lookup)
		OnError   func(w http.ResponseWriter, r *http.Request, err error)
	}
	_, _ = fmt.Fprintf(state, fmt.FormatString(state, verb),
		options{Options: o.Options, OnBlocked: o.OnBlocked, OnError: o.OnError})
}
