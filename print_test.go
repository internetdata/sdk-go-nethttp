package internetdatahttp_test

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"testing"

	internetdatahttp "github.com/internetdata/sdk-go-nethttp/v2"
	"github.com/internetdata/sdk-go/v3/middleware"
)

// Options are what an app logs at startup, and they hold the key.
func TestPrintedOptionsHoldNoKeyAndStillShowEveryField(t *testing.T) {
	options := internetdatahttp.Options{
		Options: middleware.Options[*http.Request]{
			APIKey:  "s3cretkey",
			BaseURL: "https://alice:s3cretpw@api.example.test/v",
		},
		OnBlocked: func(http.ResponseWriter, *http.Request, *middleware.Lookup) {},
		OnError:   func(http.ResponseWriter, *http.Request, error) {},
	}
	type holding struct{ Middleware internetdatahttp.Options }
	var logged bytes.Buffer
	slog.New(slog.NewTextHandler(&logged, nil)).Info("starting", "options", options)
	slog.New(slog.NewJSONHandler(&logged, nil)).Info("starting", "options", options)
	said := []string{logged.String(), fmt.Sprint(options)}
	for _, value := range []any{options, &options, holding{options}} {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q"} {
			said = append(said, fmt.Sprintf(verb, value))
		}
	}
	for _, text := range said {
		if strings.Contains(text, "s3cret") {
			t.Errorf("printed %s", text)
		}
	}

	printed := fmt.Sprintf("%+v", options)
	fields := reflect.TypeOf(options)
	for n := range fields.NumField() {
		if name := fields.Field(n).Name; !strings.Contains(printed, name+":") {
			t.Errorf("printed %s, which leaves %s out", printed, name)
		}
	}
	for _, want := range []string{"APIKey:[redacted]", "BaseURL:https://api.example.test/v", "OnBlocked:0x",
		"OnError:0x"} {
		if !strings.Contains(printed, want) {
			t.Errorf("printed %s, want it to say %s", printed, want)
		}
	}
}
