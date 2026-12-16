package analysis

import (
	"encoding/json"
	"testing"
)

// The JSON shape must stay compatible with what the Node.js CLI's analyze
// command printed (see tag node-cli-archive).
func TestNewResultJSONMatchesNodeCLI(t *testing.T) {
	got, err := json.Marshal(NewResult(FrameworkReact))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"project":{"framework":"react","router":"unknown"},"routes":[],"warnings":[]}`
	if string(got) != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestResultJSONRoundTrip(t *testing.T) {
	in := Result{
		Project:   ProjectSummary{Framework: FrameworkReact, Router: RouterReactRouter},
		Routes:    []Route{{Path: "/users/:id", Component: "User", SourceFile: "src/App.tsx", Dynamic: true}},
		EntryFile: "src/main.tsx",
		Warnings:  []Warning{{Message: "lazy route not resolved", File: "src/routes.tsx"}},
	}
	data, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var out Result
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	if out.EntryFile != in.EntryFile || out.Project != in.Project ||
		len(out.Routes) != 1 || out.Routes[0] != in.Routes[0] ||
		len(out.Warnings) != 1 || out.Warnings[0] != in.Warnings[0] {
		t.Errorf("round trip mismatch:\n in  %+v\n out %+v", in, out)
	}
}
