/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// DetectionResult holds the detection results
type DetectionResult struct {
	IsViteProject bool   `json:"isViteProject"`
	ViteVersion   string `json:"viteVersion,omitempty"`
	ReactVersion  string `json:"reactVersion,omitempty"`
	ProjectPath   string `json:"projectPath"`
	ErrorMessage  string `json:"errorMessage,omitempty"`
	IsCRADetected bool   `json:"isCRADetected"`
	Message       string `json:"message"`
}

// PackageJSON represents the structure of package.json
type PackageJSON struct {
	Name            string            `json:"name"`
	Version         string            `json:"version"`
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

// detectorCmd represents the detect command
var detectorCmd = &cobra.Command{
	Use:   "detect",
	Short: "Detects if a project uses Vite",
	Long: `Analyzes a project to determine if it's a Vite-based React application.
Rejects Create React App (CRA) projects and returns detailed information
about the Vite setup and React version.

Example:
  seamport detect --project-path ./my-app`,
	Run: func(cmd *cobra.Command, args []string) {
		projectPath, _ := cmd.Flags().GetString("project-path")
		jsonOutput, _ := cmd.Flags().GetBool("json")

		// Resolve to absolute path
		absPath, err := filepath.Abs(projectPath)
		if err != nil {
			outputError(jsonOutput, absPath, "Failed to resolve project path: "+err.Error())
			return
		}

		// Check if path exists
		if _, err := os.Stat(absPath); os.IsNotExist(err) {
			outputError(jsonOutput, absPath, "Project path does not exist: "+absPath)
			return
		}

		// Run detection
		result := detectViteProject(absPath)
		outputResult(jsonOutput, result)

		// Exit with error if not a valid Vite project
		if !result.IsViteProject {
			os.Exit(1)
		}
	},
}

// detectViteProject checks if the project is a Vite-based React app
func detectViteProject(projectPath string) DetectionResult {
	result := DetectionResult{
		ProjectPath:   projectPath,
		IsViteProject: false,
		IsCRADetected: false,
	}

	// Read package.json
	pkgJSON := readPackageJSON(projectPath)
	if pkgJSON == nil {
		result.ErrorMessage = "package.json not found in project"
		return result
	}

	// Check for Create React App indicators (MUST NOT exist)
	if isCRAProject(pkgJSON) {
		result.IsCRADetected = true
		result.ErrorMessage = "Create React App detected. This tool only supports Vite-based React projects."
		result.Message = "❌ Project is using Create React App - not supported for migration"
		return result
	}

	// Check for Vite config file
	if !hasViteConfig(projectPath) {
		result.ErrorMessage = "Vite configuration not found. No vite.config.js/ts found in project root."
		result.Message = "❌ Vite configuration not detected"
		return result
	}

	// Check for Vite in dependencies
	viteVersion := ""
	if version, exists := pkgJSON.DevDependencies["vite"]; exists {
		viteVersion = version
	} else if version, exists := pkgJSON.Dependencies["vite"]; exists {
		viteVersion = version
	}

	if viteVersion == "" {
		result.ErrorMessage = "Vite not found in package.json dependencies or devDependencies"
		result.Message = "❌ Vite not installed"
		return result
	}

	// Check for React
	reactVersion := ""
	if version, exists := pkgJSON.Dependencies["react"]; exists {
		reactVersion = version
	}

	if reactVersion == "" {
		result.ErrorMessage = "React not found in package.json dependencies"
		result.Message = "❌ React not detected"
		return result
	}

	// All checks passed - this is a valid Vite project
	result.IsViteProject = true
	result.ViteVersion = viteVersion
	result.ReactVersion = reactVersion
	result.Message = fmt.Sprintf("✅ Valid Vite + React project detected (React %s, Vite %s)", reactVersion, viteVersion)

	return result
}

// readPackageJSON reads and parses the package.json file
func readPackageJSON(projectPath string) *PackageJSON {
	packagePath := filepath.Join(projectPath, "package.json")
	data, err := os.ReadFile(packagePath)
	if err != nil {
		return nil
	}

	var pkg PackageJSON
	err = json.Unmarshal(data, &pkg)
	if err != nil {
		return nil
	}

	if pkg.Dependencies == nil {
		pkg.Dependencies = make(map[string]string)
	}
	if pkg.DevDependencies == nil {
		pkg.DevDependencies = make(map[string]string)
	}

	return &pkg
}

// isCRAProject checks for Create React App indicators
func isCRAProject(pkg *PackageJSON) bool {
	// Check for react-scripts which is the key CRA dependency
	if _, exists := pkg.Dependencies["react-scripts"]; exists {
		return true
	}
	if _, exists := pkg.DevDependencies["react-scripts"]; exists {
		return true
	}

	// Check for typical CRA structure indicators
	// CRA typically has public/index.html and src/index.js as SPA pattern
	// This is a secondary check
	return false
}

// hasViteConfig checks if vite.config.js or vite.config.ts exists
func hasViteConfig(projectPath string) bool {
	configFiles := []string{
		"vite.config.js",
		"vite.config.ts",
		"vite.config.mjs",
		"vite.config.mts",
		"vite.config.cjs",
		"vite.config.cts",
	}

	for _, configFile := range configFiles {
		configPath := filepath.Join(projectPath, configFile)
		if _, err := os.Stat(configPath); err == nil {
			return true
		}
	}

	return false
}

// outputResult outputs the detection result
func outputResult(jsonOutput bool, result DetectionResult) {
	if jsonOutput {
		data, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(data))
	} else {
		fmt.Printf("\n📦 Project Detection Results\n")
		fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
		fmt.Printf("Project Path: %s\n", result.ProjectPath)
		fmt.Printf("Vite Detected: %v\n", result.IsViteProject)
		if result.ViteVersion != "" {
			fmt.Printf("Vite Version: %s\n", result.ViteVersion)
		}
		if result.ReactVersion != "" {
			fmt.Printf("React Version: %s\n", result.ReactVersion)
		}
		if result.IsCRADetected {
			fmt.Printf("CRA Detected: Yes ⚠️\n")
		}
		fmt.Printf("\n%s\n\n", result.Message)
		if result.ErrorMessage != "" {
			fmt.Printf("Error: %s\n\n", result.ErrorMessage)
		}
	}
}

// outputError outputs an error message
func outputError(jsonOutput bool, projectPath string, errorMsg string) {
	result := DetectionResult{
		ProjectPath:   projectPath,
		IsViteProject: false,
		ErrorMessage:  errorMsg,
		Message:       "❌ " + errorMsg,
	}
	outputResult(jsonOutput, result)
	os.Exit(1)
}

func init() {
	rootCmd.AddCommand(detectorCmd)

	// Local flags
	detectorCmd.Flags().StringP("project-path", "p", ".", "Path to the project to detect (default is current directory)")
	detectorCmd.Flags().BoolP("json", "j", false, "Output results as JSON")
}
