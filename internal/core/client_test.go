package core

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// The fixtures are answers captured from a running core, not written here, so a
// change to what it serves fails these rather than passing against our guess.
func fixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("reading fixture: %v", err)
	}
	return data
}

func serving(t *testing.T, routes map[string]func(http.ResponseWriter, *http.Request)) *Client {
	t.Helper()
	mux := http.NewServeMux()
	for pattern, handler := range routes {
		mux.HandleFunc(pattern, handler)
	}
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return New(server.URL, 5*time.Second)
}

func TestRepositoriesReadsWhatTheCoreRegistered(t *testing.T) {
	client := serving(t, map[string]func(http.ResponseWriter, *http.Request){
		"/api/code/repositories": func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write(fixture(t, "repositories.json"))
		},
	})

	repositories, err := client.Repositories(context.Background())
	if err != nil {
		t.Fatalf("listing repositories: %v", err)
	}

	if len(repositories) != 1 {
		t.Fatalf("got %d repositories, want 1", len(repositories))
	}
	if repositories[0].Name != "local/sourceant" {
		t.Errorf("got name %q, want local/sourceant", repositories[0].Name)
	}
	if repositories[0].Path == "" {
		t.Error("got an empty path, want the directory the core registered")
	}
}

func TestGraphKeepsWhatTellsAFileFromAFunction(t *testing.T) {
	client := serving(t, map[string]func(http.ResponseWriter, *http.Request){
		"/api/code/graph": func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write(fixture(t, "graph.json"))
		},
	})

	graph, err := client.Graph(context.Background(), "local/sourceant", GraphOptions{})
	if err != nil {
		t.Fatalf("reading graph: %v", err)
	}

	if len(graph.Nodes) == 0 || len(graph.Links) == 0 {
		t.Fatalf("got %d nodes and %d links, want both", len(graph.Nodes), len(graph.Links))
	}
	if graph.Truncated {
		t.Error("got a truncated graph, want the whole captured scope")
	}

	var file, symbol *Node
	for i := range graph.Nodes {
		switch {
		case file == nil && slices.Contains(graph.Nodes[i].Labels, "File"):
			file = &graph.Nodes[i]
		case symbol == nil && graph.Nodes[i].Kind == "function":
			symbol = &graph.Nodes[i]
		}
	}
	if file == nil || symbol == nil {
		t.Fatal("the captured graph holds no file and function to tell apart")
	}
	// A file is a file whatever it is written in. Colouring Python files apart
	// from Go ones would be colouring the wrong question, so the language sits
	// beside the kind rather than standing in for it.
	if file.Kind != "file" || file.Language != "python" {
		t.Errorf("got kind %q language %q, want file and python", file.Kind, file.Language)
	}
	if file.Path == "" || symbol.Path == "" {
		t.Error("got a node with no path, want where the code sits")
	}
}

// A drawing sizes a node by how busy it is and colours it by which part of the
// repository it belongs to, so neither may be missing from what is read.
func TestGraphKeepsWhatSizesAndColoursANode(t *testing.T) {
	client := serving(t, map[string]func(http.ResponseWriter, *http.Request){
		"/api/code/graph": func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write(fixture(t, "graph.json"))
		},
	})

	graph, err := client.Graph(context.Background(), "local/sourceant", GraphOptions{})
	if err != nil {
		t.Fatalf("reading graph: %v", err)
	}

	if len(graph.Communities) == 0 {
		t.Fatal("the captured graph found no parts to colour")
	}
	for _, part := range graph.Communities {
		if part.Name == "" || part.Size == 0 {
			t.Errorf("got part %+v, want one saying what it is and how big", part)
		}
	}

	busiest, coloured := 0, 0
	for _, node := range graph.Nodes {
		if node.Degree > busiest {
			busiest = node.Degree
		}
		if node.Community != nil {
			coloured++
		}
	}
	if busiest == 0 {
		t.Error("no node says how many lines meet at it")
	}
	if coloured == 0 {
		t.Error("no node says which part it belongs to")
	}
}

func TestGraphPassesOnWhatNarrowsADrawing(t *testing.T) {
	var asked string
	client := serving(t, map[string]func(http.ResponseWriter, *http.Request){
		"/api/code/graph": func(w http.ResponseWriter, r *http.Request) {
			asked = r.URL.RawQuery
			_, _ = w.Write(fixture(t, "graph.json"))
		},
	})

	_, err := client.Graph(context.Background(), "local/sourceant", GraphOptions{
		PathPrefix:   "src/config/",
		IncludeTests: true,
		NodeLimit:    120,
		Focus:        "file:app/charge.py",
		Depth:        3,
		Query:        "charge",
	})
	if err != nil {
		t.Fatalf("reading graph: %v", err)
	}

	for _, want := range []string{
		"repository=local%2Fsourceant",
		"path_prefix=src%2Fconfig%2F",
		"include_tests=true",
		"node_limit=120",
		"focus=file%3Aapp%2Fcharge.py",
		"depth=3",
		"q=charge",
	} {
		if !strings.Contains(asked, want) {
			t.Errorf("query %q is missing %q", asked, want)
		}
	}
}

func TestAnUnregisteredRepositoryIsReportedAsSuch(t *testing.T) {
	client := serving(t, map[string]func(http.ResponseWriter, *http.Request){
		"/api/code/graph": func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write(fixture(t, "unknown_repository.json"))
		},
	})

	_, err := client.Graph(context.Background(), "acme/nope", GraphOptions{})

	var coreError *Error
	if !errors.As(err, &coreError) {
		t.Fatalf("got %v, want a core error", err)
	}
	if !coreError.NotFound() {
		t.Errorf("got status %d, want 404", coreError.StatusCode)
	}
	if !strings.Contains(coreError.Error(), "not registered on this machine") {
		t.Errorf("got %q, want the reason the core gave", coreError.Error())
	}
}

func TestHealthyIsFalseWhenTheCoreIsNotThere(t *testing.T) {
	client := New("http://127.0.0.1:1", 200*time.Millisecond)

	if client.Healthy(context.Background()) {
		t.Error("reported a core that is not listening as healthy")
	}
}

// Everything the core says about a review has to survive the trip through
// here. This is decoded into a struct and encoded again on the way out, so a
// field nobody named is dropped without a word: the commits a branch is ahead
// by went missing that way, and the page that drew them looked simply empty.
func TestNothingTheCoreSaysAboutAReviewIsDroppedInTransit(t *testing.T) {
	execution := fixture(t, "review-execution.json")
	client := serving(t, map[string]func(http.ResponseWriter, *http.Request){
		"/api/local/reviews/abc": func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"data":{
				"id":"abc","repository":"acme/billing","status":"done",
				"review":{
					"where":{"branch":"work","against":"main","commits":18},
					"commits":[{"sha":"1111111","author":"Nobody","at":"2026-08-29T00:00:00Z","subject":"First","body":"why"}],
					"changed":[{"path":"a.py","change":"modified","patch":"@@"}],
					"review":{"verdict":"COMMENT","suggestions":[
						{"path":"a.py","start_line":2,"comment":"c","category":"BUG",
						 "existing_code":"was","suggested_code":"is"}
					],"execution":` + string(execution) + `}
				}
			}}`))
		},
	})

	read, err := client.Reviewed(context.Background(), "abc")
	if err != nil {
		t.Fatalf("reading a review: %v", err)
	}

	if got := len(read.Review.Commits); got != 1 {
		t.Fatalf("got %d commits, want 1", got)
	}
	if got := read.Review.Commits[0].Subject; got != "First" {
		t.Fatalf("got subject %q, want First", got)
	}
	if got := read.Review.Where.Commits; got != 18 {
		t.Fatalf("got %d commits ahead, want 18", got)
	}

	suggestions := read.Review.Read.Suggestions
	if !strings.Contains(string(read.Review.Read.Execution), "review-0") {
		t.Fatal("review execution details were dropped")
	}
	if len(suggestions) != 1 {
		t.Fatalf("got %d suggestions, want 1", len(suggestions))
	}
	if got := suggestions[0].ExistingCode; got != "was" {
		t.Fatalf("got existing code %q, want was", got)
	}
}

func TestARequirementAReviewBreaksSurvivesTheTrip(t *testing.T) {
	captured := fixture(t, "review-requirements.json")
	client := serving(t, map[string]func(http.ResponseWriter, *http.Request){
		"/api/local/reviews/75550ec703624d93aefee267893f5c98": func(w http.ResponseWriter, r *http.Request) {
			w.Write(captured)
		},
	})

	read, err := client.Reviewed(context.Background(), "75550ec703624d93aefee267893f5c98")
	if err != nil {
		t.Fatalf("reading a review: %v", err)
	}

	if read.Review.Ready {
		t.Error("a review that breaks requirements read as ready")
	}
	if got := len(read.Review.Requirements); got != 5 {
		t.Fatalf("got %d requirement verdicts, want 5", got)
	}
	first := read.Review.Requirements[0]
	if first.ID != "FR-Verify.mark_failed" || first.Verdict != "breaks" || first.Reason == "" || len(first.Files) == 0 {
		t.Errorf("got %+v", first)
	}
	encoded, _ := json.Marshal(read)
	if !strings.Contains(string(encoded), `"verdict":"breaks"`) {
		t.Error("the verdict was dropped on the way out")
	}
}
