// The corpus's forwardedPort through a real request: a proxy writes the
// visitor's address into X-Forwarded-For with its port.

package internetdatahttp_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"testing"

	internetdatahttp "github.com/internetdata/sdk-go-nethttp/v2"
	"github.com/internetdata/sdk-go/v3/middleware"
)

type forwardedCase struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Asked   string `json:"asked"`
}

func corpusForwardedCases(t *testing.T) []forwardedCase {
	t.Helper()
	raw, err := os.ReadFile("testdata/testdata.json")
	if err != nil {
		t.Fatalf("reading the corpus: %v", err)
	}
	var data struct {
		Middleware struct {
			ForwardedPort struct {
				Cases []forwardedCase `json:"cases"`
			} `json:"forwardedPort"`
		} `json:"middleware"`
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatalf("parsing the corpus: %v", err)
	}
	cases := data.Middleware.ForwardedPort.Cases
	if len(cases) == 0 {
		t.Fatal("the corpus carries no forwardedPort cases")
	}
	return cases
}

func TestAForwardedAddressWithItsPortIsLookedUpAndRefused(t *testing.T) {
	for _, c := range corpusForwardedCases(t) {
		t.Run(c.Name, func(t *testing.T) {
			vpn := paidAnswer(t)
			vpn["is_vpn"] = true
			api := newAPI(t, vpn)
			mw, err := internetdatahttp.New(internetdatahttp.Options{
				Options: middleware.Options[*http.Request]{
					Client:         api.client(t),
					IPSelector:     internetdatahttp.XFFIPSelector(1),
					BlockCondition: middleware.Conditions{{"is_vpn": true}},
				},
				OnBlocked: func(w http.ResponseWriter, _ *http.Request, lookup *middleware.Lookup) {
					w.Header().Set("X-Handed", lookup.IP)
					w.WriteHeader(http.StatusForbidden)
				},
			})
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			server := httptest.NewServer(mw(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})))
			t.Cleanup(server.Close)

			request, err := http.NewRequest(http.MethodGet, server.URL+"/", nil)
			if err != nil {
				t.Fatalf("NewRequest: %v", err)
			}
			request.Header.Set("X-Forwarded-For", "6.6.6.6, "+c.Address)
			response, err := http.DefaultClient.Do(request)
			if err != nil {
				t.Fatalf("Do: %v", err)
			}
			response.Body.Close()
			if handed := response.Header.Get("X-Handed"); response.StatusCode != http.StatusForbidden || handed != c.Asked {
				t.Errorf("%q: answered %d and handed the app %q, want 403 and %q", c.Address, response.StatusCode,
					handed, c.Asked)
			}
			if asked := api.addresses(); !slices.Equal(asked, []string{c.Asked}) {
				t.Errorf("%q: asked about %q, want %q once", c.Address, asked, c.Asked)
			}
		})
	}
}
