package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

type seen struct {
	method, path, contentType, authorization, host string
	body                                           string
}

func fakeCore(t *testing.T, answer []byte) (*httptest.Server, *[]seen) {
	t.Helper()
	var asked []seen
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		asked = append(asked, seen{
			method:        r.Method,
			path:          r.URL.RequestURI(),
			contentType:   r.Header.Get("Content-Type"),
			authorization: r.Header.Get("Authorization"),
			host:          r.Host,
			body:          string(body),
		})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(answer)
	}))
	t.Cleanup(core.Close)
	return core, &asked
}

func through(t *testing.T, server *Server, method, target, origin, contentType, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, "http://127.0.0.1:8930"+target, strings.NewReader(body))
	if origin != "" {
		request.Header.Set("Origin", origin)
	}
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	request.Header.Set("Authorization", "Bearer someone-elses")
	recorder := httptest.NewRecorder()
	server.Handler().ServeHTTP(recorder, request)
	return recorder
}

func TestSpecsAreReadFromTheCoreAsItServesThem(t *testing.T) {
	listed, err := os.ReadFile("testdata/specs-list.json")
	if err != nil {
		t.Fatal(err)
	}
	core, asked := fakeCore(t, listed)
	server := New(&stubReader{}, stubSupervisor{}, "dev", core.URL)

	response := through(t, server, http.MethodGet, "/api/specs?repo=", "", "", "")

	if response.Code != http.StatusOK || response.Body.String() != string(listed) {
		t.Fatalf("got %d %q, want the core's answer unchanged", response.Code, response.Body.String())
	}
	if len(*asked) != 1 || (*asked)[0].path != "/api/specs?repo=" {
		t.Fatalf("the core was asked %+v", *asked)
	}
	if (*asked)[0].authorization != "" {
		t.Error("forwarded a credential the core would act on")
	}
	if (*asked)[0].host != strings.TrimPrefix(core.URL, "http://") {
		t.Errorf("the core saw host %q", (*asked)[0].host)
	}
}

func TestThisMachinesPageApprovesASpec(t *testing.T) {
	core, asked := fakeCore(t, []byte(`{"status":"success"}`))
	server := New(&stubReader{}, stubSupervisor{}, "dev", core.URL)

	response := through(t, server, http.MethodPost, "/api/specs/checkout/approve",
		"http://127.0.0.1:8930", "application/json", `{"revision":"abc"}`)

	if response.Code != http.StatusOK {
		t.Fatalf("got %d: %s", response.Code, response.Body.String())
	}
	if (*asked)[0].body != `{"revision":"abc"}` || (*asked)[0].method != http.MethodPost {
		t.Errorf("the core was asked %+v", (*asked)[0])
	}
}

func TestAnotherSiteCannotWriteThroughTheAgent(t *testing.T) {
	core, asked := fakeCore(t, []byte(`{}`))
	server := New(&stubReader{}, stubSupervisor{}, "dev", core.URL)

	for _, attempt := range []struct {
		name, origin, contentType string
		want                      int
	}{
		{"another origin", "https://evil.example", "application/json", http.StatusForbidden},
		{"a form post", "", "text/plain", http.StatusUnsupportedMediaType},
		{"no body type", "", "", http.StatusUnsupportedMediaType},
	} {
		response := through(t, server, http.MethodPost, "/api/requirements/results",
			attempt.origin, attempt.contentType, `{}`)
		if response.Code != attempt.want {
			t.Errorf("%s: got %d, want %d", attempt.name, response.Code, attempt.want)
		}
	}
	if len(*asked) != 0 {
		t.Errorf("the core was asked %d times, want none", len(*asked))
	}
}

func TestANameThatIsNotThisMachineIsRefused(t *testing.T) {
	core, asked := fakeCore(t, []byte(`{}`))
	server := New(&stubReader{}, stubSupervisor{}, "dev", core.URL)

	request := httptest.NewRequest(http.MethodGet, "http://rebound.example:8930/api/specs", nil)
	recorder := httptest.NewRecorder()
	server.Handler().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden || len(*asked) != 0 {
		t.Fatalf("got %d with %d core calls, want 403 and none", recorder.Code, len(*asked))
	}
}

func TestTheAddressClientsAreGivenReachesMCPWithoutARedirect(t *testing.T) {
	core, asked := fakeCore(t, []byte(`{"jsonrpc":"2.0","id":1,"result":{}}`))
	server := New(&stubReader{}, stubSupervisor{}, "dev", core.URL)

	response := through(t, server, http.MethodPost, "/mcp", "", "application/json", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)

	if response.Code != http.StatusOK {
		t.Fatalf("got %d", response.Code)
	}
	if got := (*asked)[0].path; got != "/mcp/" {
		t.Errorf("the core was asked for %q, which it redirects", got)
	}
}
