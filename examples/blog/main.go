// Command blog runs the detector on an HTML article.
//
//	go run ./examples/blog
package main

import (
	"fmt"

	slop "github.com/aguzmans/ai-slop-detector"
)

func main() {
	html := `<h2>Why This Matters</h2>
<p>It is not just a faster cache. It is a new layer of the stack.</p>
<p>Teams that measure the result win. Teams that measure the input wait.</p>`

	report := slop.AnalyzeSlop(html, slop.SlopOptions{Format: slop.FormatHTML})
	for _, f := range report.Findings {
		fmt.Printf("%s (%s) x%d: %v\n  fix: %s\n",
			f.Kind, f.Scope, f.Issue.Count, f.Issue.Examples, f.Issue.Instruction)
	}
}
