// A capped answer is a failed lookup to the middleware: the visitor is let
// through with nothing attached but the reason, a FailClosed middleware refuses
// them, and one error-level line a minute names quota_exceeded however many
// requests fail open.

package internetdatahttp_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"

	internetdatahttp "github.com/internetdata/sdk-go-nethttp/v2"
	"github.com/internetdata/sdk-go/v3/middleware"
)

// A log whose lines can be read back from the goroutines serving requests.
type lines struct {
	mu   sync.Mutex
	text strings.Builder
}

func (l *lines) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.text.Write(p)
}

func (l *lines) errors() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	var found []string
	for line := range strings.SplitSeq(l.text.String(), "\n") {
		if strings.Contains(line, "level=ERROR") {
			found = append(found, line)
		}
	}
	return found
}

// The corpus's capped case: the body served, and what a middleware does with it.
func cappedCase(t *testing.T) map[string]any {
	t.Helper()
	raw, err := os.ReadFile("testdata/testdata.json")
	if err != nil {
		t.Fatalf("reading the corpus: %v", err)
	}
	var data struct {
		Middleware struct {
			Capped struct {
				Body   map[string]any `json:"body"`
				Expect struct {
					Attached   bool   `json:"attached"`
					FailOpen   string `json:"failOpen"`
					FailClosed string `json:"failClosed"`
					Log        struct {
						Level            string `json:"level"`
						Names            string `json:"names"`
						AtMostPerSeconds int    `json:"atMostPerSeconds"`
					} `json:"log"`
				} `json:"expect"`
			} `json:"capped"`
		} `json:"middleware"`
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatalf("parsing the corpus: %v", err)
	}
	capped := data.Middleware.Capped
	if capped.Body["cap_reached"] != true || capped.Expect.Attached || capped.Expect.FailOpen != "next" ||
		capped.Expect.FailClosed != "refuse" || capped.Expect.Log.Level != "error" ||
		capped.Expect.Log.Names != "quota_exceeded" || capped.Expect.Log.AtMostPerSeconds != 60 {
		t.Fatalf("the corpus's capped case is not the one this suite pins: %+v", capped)
	}
	return capped.Body
}

func TestACappedLookupLetsTheVisitorThroughWithNothingAttachedAndLogsOncePerMinute(t *testing.T) {
	api := newAPI(t, cappedCase(t))
	var log lines
	call := serve(t, internetdatahttp.Options{Options: middleware.Options[*http.Request]{
		Client:         api.client(t),
		IPSelector:     fixedIP,
		BlockCondition: middleware.Conditions{{"location": middleware.BlockCondition{"country": "AT"}}},
		Logger:         slog.New(slog.NewTextHandler(&log, nil)),
	}})
	for range 4 {
		status, out := call(nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200: a capped lookup fails open", status)
		}
		if !out.Attached || out.IP != publicIP || out.Country != "" || !strings.Contains(out.Err, "quota_exceeded") {
			t.Fatalf("the handler saw %+v, want the lookup's quota_exceeded and no answer", out)
		}
	}
	if got := len(api.addresses()); got != 4 {
		t.Errorf("the API was asked %d times, want 4: the client here has no cache", got)
	}
	if got := log.errors(); len(got) != 1 || !strings.Contains(got[0], "quota_exceeded") {
		t.Errorf("logged %q, want one error-level line naming quota_exceeded", got)
	}
}

func TestFailClosedRefusesACappedLookup(t *testing.T) {
	api := newAPI(t, cappedCase(t))
	call := serve(t, internetdatahttp.Options{Options: middleware.Options[*http.Request]{
		Client:     api.client(t),
		IPSelector: fixedIP,
		FailClosed: true,
	}})
	if status, out := call(nil); status != http.StatusForbidden || out.Attached {
		t.Errorf("status = %d, handler reached = %v, want 403 and the handler never reached", status, out.Attached)
	}
}
