// Command subset runs only two detectors.
//
//	go run ./examples/subset
package main

import (
	"fmt"

	slop "github.com/aguzmans/ai-slop-detector"
)

func main() {
	text := "The launch moved fast, the docs stayed still. It is not a rewrite, it is a rescue."

	report := slop.AnalyzeSlop(text, slop.SlopOptions{
		Format: slop.FormatPlain,
		Kinds:  []slop.SlopKind{slop.KindCommaSplice, slop.KindNotOnlyButAlso},
	})

	fmt.Printf("%d finding(s)\n", len(report.Findings))
	fmt.Printf("comma splices: %d\n", report.CountKind(slop.KindCommaSplice))
	fmt.Printf("antithesis:    %d\n", report.CountKind(slop.KindNotOnlyButAlso))
}
