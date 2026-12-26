// What the middleware says of a failed lookup and of a missing key, and how much
// of a long User-Agent it sends, through a real request cycle.

package internetdatahttp_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	internetdatahttp "github.com/internetdata/sdk-go-nethttp/v2"
	"github.com/internetdata/sdk-go/v3/middleware"
)

type logLine struct{ level, msg string }

// A slog handler that keeps each line's level and message.
type journal struct {
	mu    sync.Mutex
	lines []logLine
}

func (j *journal) Enabled(context.Context, slog.Level) bool { return true }

func (j *journal) Handle(_ context.Context, record slog.Record) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.lines = append(j.lines, logLine{level: record.Level.String(), msg: record.Message})
	return nil
}

func (j *journal) WithAttrs([]slog.Attr) slog.Handler { return j }

func (j *journal) WithGroup(string) slog.Handler { return j }

func (j *journal) seen() []logLine {
	j.mu.Lock()
	defer j.mu.Unlock()
	return slices.Clone(j.lines)
}

type failureCorpus struct {
	Middleware struct {
		FailedLookups struct {
			Condition json.RawMessage `json:"condition"`
			Cases     []struct {
				Name    string            `json:"name"`
				Status  int               `json:"status"`
				Headers map[string]string `json:"headers"`
				Body    map[string]string `json:"body"`
				Log     *struct {
					Level string `json:"level"`
					Names string `json:"names"`
				} `json:"log"`
			} `json:"cases"`
		} `json:"failedLookups"`
		NoKey struct {
			Keys     []*string `json:"keys"`
			Warnings int       `json:"warnings"`
			Names    string    `json:"names"`
		} `json:"noKey"`
		LongAgent struct {
			IP        string          `json:"ip"`
			Condition json.RawMessage `json:"condition"`
			Agents    []struct {
				Prefix    string `json:"prefix"`
				Repeat    string `json:"repeat"`
				Times     int    `json:"times"`
				SentBytes int    `json:"sentBytes"`
			} `json:"agents"`
		} `json:"longAgent"`
	} `json:"middleware"`
}

func failures(t *testing.T) failureCorpus {
	t.Helper()
	raw, err := os.ReadFile("testdata/testdata.json")
	if err != nil {
		t.Fatalf("reading the corpus: %v", err)
	}
	var data failureCorpus
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatalf("parsing the corpus: %v", err)
	}
	if len(data.Middleware.FailedLookups.Cases) == 0 || len(data.Middleware.NoKey.Keys) == 0 ||
		len(data.Middleware.LongAgent.Agents) == 0 {
		t.Fatal("the corpus has no failedLookups, noKey or longAgent cases")
	}
	return data
}

func TestCorpusAFailedLookupIsSaidOnceAMinute(t *testing.T) {
	data := failures(t).Middleware.FailedLookups
	for _, c := range data.Cases {
		for _, failClosed := range []bool{false, true} {
			outcome, status := "let through", http.StatusOK
			if failClosed {
				outcome, status = "refused", http.StatusForbidden
			}
			t.Run(c.Name+" "+outcome, func(t *testing.T) {
				origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					for name, value := range c.Headers {
						w.Header().Set(name, value)
					}
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(c.Status)
					_ = json.NewEncoder(w).Encode(c.Body)
				}))
				t.Cleanup(origin.Close)
				log := &journal{}
				call := serve(t, internetdatahttp.Options{Options: middleware.Options[*http.Request]{
					APIKey:         "key",
					BaseURL:        origin.URL,
					BlockCondition: toConditions(t, data.Condition),
					FailClosed:     failClosed,
					IPSelector:     func(*http.Request) string { return publicIP },
					Logger:         slog.New(log),
				}})

				for range 3 {
					got, out := call(nil)
					if got != status {
						t.Errorf("status = %d, want %d", got, status)
					}
					if !failClosed && (!out.Attached || out.Err == "" || out.Country != "") {
						t.Errorf("attached %+v, want the failure and no answer", out)
					}
				}

				var want []logLine
				switch {
				case c.Log == nil:
				case c.Log.Names == "bad_request":
					want = []logLine{{"ERROR", "a lookup raised bad_request: it was answered with a 404, which " +
						"the API answers no address with, so requests are not being checked. This one was " +
						outcome + ", with nothing attached. Check the base URL (logged at most once a minute)."}}
				case c.Log.Level == "error":
					want = []logLine{{"ERROR", "a lookup raised " + c.Log.Names + ": the API refused this API key, " +
						"so requests are not being checked. This one was " + outcome + ", with nothing attached. " +
						"Set a key that works (logged at most once a minute)."}}
				default:
					want = []logLine{{"WARN", "a lookup raised " + c.Log.Names + ", so this request was " + outcome +
						" without being checked (logged at most once a minute)."}}
				}
				if got := log.seen(); !slices.Equal(got, want) {
					t.Errorf("logged %q, want %q", got, want)
				}
			})
		}
	}
}

func TestCorpusAMissingKeyIsSaidWhenTheMiddlewareIsBuilt(t *testing.T) {
	data := failures(t).Middleware.NoKey
	build := func(key string) []logLine {
		log := &journal{}
		if _, err := internetdatahttp.New(internetdatahttp.Options{Options: middleware.Options[*http.Request]{
			APIKey: key, Logger: slog.New(log),
		}}); err != nil {
			t.Fatalf("New: %v", err)
		}
		return log.seen()
	}
	for _, key := range data.Keys {
		given := ""
		if key != nil {
			given = *key
		}
		got := build(given)
		if len(got) != data.Warnings || got[0].level != "WARN" || !strings.Contains(got[0].msg, data.Names) {
			t.Errorf("key %q: logged %q, want one warning naming %q", given, got, data.Names)
		}
	}
	if got := build("key"); len(got) != 0 {
		t.Errorf("with a key: logged %q", got)
	}
}

func TestCorpusALongAgentIsCutAndStillBlocked(t *testing.T) {
	data := failures(t).Middleware.LongAgent
	for _, c := range data.Agents {
		t.Run(c.Repeat, func(t *testing.T) {
			agent := c.Prefix + strings.Repeat(c.Repeat, c.Times)
			answer := freeAnswer(t)
			var mu sync.Mutex
			var sent []string
			origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				sent = append(sent, r.URL.Query().Get("user_agent"))
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(about(answer, data.IP, "is_vpn", true))
			}))
			t.Cleanup(origin.Close)
			call := serve(t, internetdatahttp.Options{Options: middleware.Options[*http.Request]{
				APIKey:         "key",
				BaseURL:        origin.URL,
				BlockCondition: toConditions(t, data.Condition),
				AllowBots:      true,
				IPSelector:     func(*http.Request) string { return data.IP },
				Logger:         slog.New(&journal{}),
			}})

			status, _ := call(map[string]string{"User-Agent": agent})

			if status != http.StatusForbidden {
				t.Errorf("status = %d, want a refusal", status)
			}
			mu.Lock()
			defer mu.Unlock()
			if len(sent) != 1 || sent[0] != agent[:c.SentBytes] {
				t.Errorf("sent %d lookup(s), %d bytes of agent, want one with the first %d", len(sent),
					len(strings.Join(sent, "")), c.SentBytes)
			}
		})
	}
}
