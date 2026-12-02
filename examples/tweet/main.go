// Command tweet runs the detector on a plain-text social post.
//
//	go run ./examples/tweet
package main

import (
	"fmt"
	"os"

	slop "github.com/aguzmans/ai-slop-detector"
)

func main() {
	text := "The token meter climbs, the ticket sits untouched."

	report := slop.AnalyzeSlop(text, slop.SlopOptions{Format: slop.FormatPlain})
	if len(report.Findings) == 0 {
		fmt.Println("clean")
		return
	}

	for _, f := range report.Findings {
		fmt.Printf("%s x%d: %v\n  fix: %s\n", f.Kind, f.Issue.Count, f.Issue.Examples, f.Issue.Instruction)
	}
	os.Exit(1)
}
