package repocheck

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"regexp"
	"strings"
)

// NetworkReference is one use of the network in code the Go import rules cannot
// see: a native source file, or the C preamble of a Go file.
type NetworkReference struct {
	FilePath   string
	LineNumber int
	Text       string
}

// nativeSourceSuffixes are the languages cgo compiles beside Go.
var nativeSourceSuffixes = map[string]bool{".c": true, ".h": true, ".m": true, ".mm": true, ".cc": true, ".cpp": true}

// nativeNetworkPattern names the ways Apple's frameworks and C reach a network.
// It matches text, comments included, so a false alarm is possible and a use
// through a name built at run time is not seen; review covers that.
var nativeNetworkPattern = regexp.MustCompile(strings.Join([]string{
	`\b(NSURLSession|NSURLConnection|NSURLDownload|NSNetService|NWConnection|WKWebView|WebView)\b`,
	`\bCF(Socket|HTTP|Host|NetService)\w*`,
	`\b(CFStreamCreatePair\w+|nw_\w+|getaddrinfo|gethostbyname)\b`,
	`\w+WithContentsOfURL\b`,
	`\bsocket\s*\(`,
	`<(Network|CFNetwork|WebKit)/`,
	`<(sys/socket\.h|netdb\.h|netinet/|arpa/)`,
	`-framework\s+(Network|CFNetwork|WebKit)\b`,
}, "|"))

// FindNetworkReferences applies the offline rule to native code, which
// FindNetworkImports cannot read.
func FindNetworkReferences(moduleRoot string) ([]NetworkReference, error) {
	var references []NetworkReference
	collect := func(relativePath string, text string, firstLine int) {
		for lineIndex, line := range strings.Split(text, "\n") {
			for _, match := range nativeNetworkPattern.FindAllString(line, -1) {
				references = append(references, NetworkReference{
					FilePath: relativePath, LineNumber: firstLine + lineIndex, Text: strings.TrimSuffix(match, "/"),
				})
			}
		}
	}
	skipDirectory := func(relativePath string, directoryName string) bool {
		return isDirectoryTheGoToolIgnores(directoryName)
	}
	visitFile := func(absolutePath string, relativePath string) error {
		if strings.HasSuffix(relativePath, ".go") {
			return visitCgoPreambles(absolutePath, relativePath, collect)
		}
		if !nativeSourceSuffixes[path.Ext(relativePath)] {
			return nil
		}
		contents, readError := os.ReadFile(absolutePath)
		if readError != nil {
			return fmt.Errorf("reading '%s': %w", relativePath, readError)
		}
		collect(relativePath, string(contents), 1)
		return nil
	}
	if walkError := walkFiles(moduleRoot, skipDirectory, visitFile); walkError != nil {
		return nil, walkError
	}
	return references, nil
}

// visitCgoPreambles hands over each comment cgo compiles: the one directly
// above import "C".
func visitCgoPreambles(absolutePath string, relativePath string, collect func(relativePath string, text string, firstLine int)) error {
	fileSet := token.NewFileSet()
	parsedFile, parseError := parser.ParseFile(fileSet, absolutePath, nil, parser.ImportsOnly|parser.ParseComments)
	if parseError != nil {
		return fmt.Errorf("parsing '%s': %w", relativePath, parseError)
	}
	for _, declaration := range parsedFile.Decls {
		importDeclaration, isGeneral := declaration.(*ast.GenDecl)
		if !isGeneral {
			continue
		}
		for _, specification := range importDeclaration.Specs {
			importSpecification, isImport := specification.(*ast.ImportSpec)
			if !isImport || importSpecification.Path.Value != `"C"` {
				continue
			}
			preamble := importSpecification.Doc
			if preamble == nil {
				preamble = importDeclaration.Doc
			}
			if preamble == nil {
				continue
			}
			for _, comment := range preamble.List {
				collect(relativePath, comment.Text, fileSet.Position(comment.Pos()).Line)
			}
		}
	}
	return nil
}
