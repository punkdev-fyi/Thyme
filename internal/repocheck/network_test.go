package repocheck

import "testing"

func TestFindNetworkImports_FlagsEveryNetworkImportInEveryPackage(t *testing.T) {
	testCases := []struct {
		name         string
		relativePath string
		importPath   string
	}{
		{name: "net in the shell, which may use syscall but not the network", relativePath: "internal/desktop/update.go", importPath: "net"},
		{name: "net/http in the entry point", relativePath: "cmd/thyme/fetch.go", importPath: "net/http"},
		{name: "net/netip in a pure package", relativePath: "internal/render/addresses.go", importPath: "net/netip"},
		{name: "crypto/tls in a tool", relativePath: "tools/repocheck/upload.go", importPath: "crypto/tls"},
		{name: "x/net in a test file", relativePath: "internal/settings/remote_test.go", importPath: "golang.org/x/net/html"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			fixtureRoot := writeFixtureTree(t, map[string]string{
				testCase.relativePath: "package planted\n\nimport _ \"" + testCase.importPath + "\"\n",
			})

			violations, findError := FindNetworkImports(fixtureRoot)
			if findError != nil {
				t.Fatalf("unexpected error: %v", findError)
			}

			if len(violations) != 1 || violations[0].ImportPath != testCase.importPath || violations[0].FilePath != testCase.relativePath {
				t.Errorf("expected %s in %s flagged, got %+v", testCase.importPath, testCase.relativePath, violations)
			}
		})
	}
}

func TestFindNetworkImports_DoesNotFlagPathsThatOnlyStartWithNet(t *testing.T) {
	fixtureRoot := writeFixtureTree(t, map[string]string{
		"internal/render/render.go": "package render\n\nimport (\n\t_ \"netstuff/example\"\n\t_ \"crypto/sha256\"\n\t_ \"golang.org/x/network\"\n)\n",
	})

	violations, findError := FindNetworkImports(fixtureRoot)
	if findError != nil {
		t.Fatalf("unexpected error: %v", findError)
	}

	if len(violations) != 0 {
		t.Errorf("expected only real network packages to be flagged, got %+v", violations)
	}
}

func TestFindNetworkImports_IgnoresDirectoriesTheGoToolIgnores(t *testing.T) {
	fixtureRoot := writeFixtureTree(t, map[string]string{
		"internal/render/testdata/sample.go": "package sample\n\nimport _ \"net\"\n",
	})

	violations, findError := FindNetworkImports(fixtureRoot)
	if findError != nil {
		t.Fatalf("unexpected error: %v", findError)
	}

	if len(violations) != 0 {
		t.Errorf("expected testdata to be skipped, got %+v", violations)
	}
}

// Specification 11 covers Thyme's own code in any language.
func TestFindNetworkReferences_FlagsNativeCodeAndCgoPreambles(t *testing.T) {
	testCases := []struct {
		name, relativePath, contents, expected string
		line                                   int
	}{
		{name: "a URL session", relativePath: "internal/desktop/a.m", contents: "#import <Cocoa/Cocoa.h>\n[NSURLSession sharedSession];\n", expected: "NSURLSession", line: 2},
		{name: "a hidden fetch", relativePath: "internal/desktop/a.m", contents: "[NSData dataWithContentsOfURL:address];\n", expected: "dataWithContentsOfURL", line: 1},
		{name: "a socket", relativePath: "internal/desktop/a.c", contents: "int s = socket(AF_INET, SOCK_STREAM, 0);\n", expected: "socket(", line: 1},
		{name: "a network header", relativePath: "internal/desktop/a.h", contents: "\n#include <sys/socket.h>\n", expected: "<sys/socket.h", line: 2},
		{name: "a framework in a cgo preamble", relativePath: "internal/desktop/a.go", contents: "package a\n\n/*\n#cgo LDFLAGS: -framework CFNetwork\n*/\nimport \"C\"\n", expected: "-framework CFNetwork", line: 4},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			root := writeFixtureTree(t, map[string]string{testCase.relativePath: testCase.contents})

			references, findError := FindNetworkReferences(root)
			if findError != nil {
				t.Fatalf("unexpected error: %v", findError)
			}

			expected := NetworkReference{FilePath: testCase.relativePath, LineNumber: testCase.line, Text: testCase.expected}
			if len(references) != 1 || references[0] != expected {
				t.Errorf("expected %+v, got %+v", expected, references)
			}
		})
	}
}

func TestFindNetworkReferences_LeavesOrdinaryCodeAlone(t *testing.T) {
	root := writeFixtureTree(t, map[string]string{
		"internal/desktop/a.m":  "#import <Cocoa/Cocoa.h>\n// Nothing here opens a socket.\n[NSWorkspace sharedWorkspace];\n",
		"internal/desktop/a.go": "package a\n\nconst name = \"NSURLSession\"\n",
	})

	references, findError := FindNetworkReferences(root)
	if findError != nil || len(references) != 0 {
		t.Errorf("expected nothing flagged, got %+v, %v", references, findError)
	}
}
