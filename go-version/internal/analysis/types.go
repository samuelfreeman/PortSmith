// Package analysis defines the data model produced by project detection and
// analysis. It is a port of the types from the archived Node.js CLI
// (node-version/packages/cli/src/types, tag node-cli-archive).
package analysis

// PackageManager is the JavaScript package manager a project uses.
type PackageManager string

const (
	PackageManagerNPM  PackageManager = "npm"
	PackageManagerPNPM PackageManager = "pnpm"
	PackageManagerYarn PackageManager = "yarn"
	PackageManagerBun  PackageManager = "bun"
)

// ProjectType is the kind of React project (build tooling) detected.
type ProjectType string

const (
	ProjectTypeCRA     ProjectType = "cra"
	ProjectTypeVite    ProjectType = "vite"
	ProjectTypeNext    ProjectType = "next"
	ProjectTypeUnknown ProjectType = "unknown"
)

// ProjectInfo describes the project being analyzed.
type ProjectInfo struct {
	RootPath       string         `json:"rootPath"`
	PackageManager PackageManager `json:"packageManager"`
	ProjectType    ProjectType    `json:"projectType"`
	IsTypeScript   bool           `json:"isTypeScript"`
}

// Framework is the UI framework of the analyzed project.
type Framework string

const FrameworkReact Framework = "react"

// Router is the client-side routing library of the analyzed project.
type Router string

const (
	RouterReactRouter Router = "react-router"
	RouterNone        Router = "none"
	RouterUnknown     Router = "unknown"
)

// ProjectSummary is the framework and router an analysis found.
type ProjectSummary struct {
	Framework Framework `json:"framework"`
	Router    Router    `json:"router"`
}

// Route is a single route discovered in the project.
type Route struct {
	Path       string `json:"path"`
	Component  string `json:"component"`
	SourceFile string `json:"sourceFile"`
	Dynamic    bool   `json:"dynamic"`
}

// Warning flags something the analysis could not handle confidently.
type Warning struct {
	Message string `json:"message"`
	File    string `json:"file,omitempty"`
}

// Result is the output of `portsmith analyze`.
type Result struct {
	Project   ProjectSummary `json:"project"`
	Routes    []Route        `json:"routes"`
	EntryFile string         `json:"entryFile,omitempty"`
	Warnings  []Warning      `json:"warnings"`
}

// NewResult returns a Result for the given framework with an unknown router
// and empty (non-nil) route and warning lists, so they encode as [] in JSON.
func NewResult(framework Framework) Result {
	return Result{
		Project:  ProjectSummary{Framework: framework, Router: RouterUnknown},
		Routes:   []Route{},
		Warnings: []Warning{},
	}
}
