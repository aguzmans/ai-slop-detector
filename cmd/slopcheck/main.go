package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	slop "github.com/aguzmans/ai-slop-detector"
)

type finding struct {
	Kind     string   `json:"kind"`
	Severity string   `json:"severity"`
	Scope    string   `json:"scope"`
	Count    int      `json:"count"`
	Examples []string `json:"examples,omitempty"`
	Fix      string   `json:"fix"`
}

type output struct {
	TotalFindings    int       `json:"total_findings"`
	TotalOccurrences int       `json:"total_occurrences"`
	Findings         []finding `json:"findings"`
}

// version is set by GoReleaser: -X main.version={{.Version}}.
var version = "dev"

func main() {
	file := flag.String("file", "", "read input from this file instead of stdin")
	plain := flag.Bool("plain", false, "treat input as plain text (tweets, LinkedIn, markdown) instead of HTML")
	asJSON := flag.Bool("json", false, "emit JSON")
	failOnFindings := flag.Bool("fail-on-findings", false, "exit 1 when any tell is found")
	kindsFlag := flag.String("kinds", "", "comma-separated detector kinds to run (default: every non-advisory kind)")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("slopcheck %s\n", version)
		return
	}

	var (
		in  []byte
		err error
	)
	if *file != "" {
		in, err = os.ReadFile(*file)
	} else {
		in, err = io.ReadAll(os.Stdin)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	format := slop.FormatHTML
	if *plain {
		format = slop.FormatPlain
	}
	opts := slop.SlopOptions{Format: format}
	if *kindsFlag != "" {
		for _, k := range strings.Split(*kindsFlag, ",") {
			k = strings.TrimSpace(k)
			if k == "" {
				continue
			}
			kind := slop.SlopKind(k)
			if _, ok := slop.CatalogEntry(kind); !ok {
				valid := make([]string, 0, len(slop.AllSlopKinds()))
				for _, known := range slop.AllSlopKinds() {
					valid = append(valid, string(known))
				}
				fmt.Fprintf(os.Stderr, "unknown kind %q; valid kinds: %s\n", k, strings.Join(valid, ", "))
				os.Exit(2)
			}
			opts.Kinds = append(opts.Kinds, kind)
		}
	}
	report := slop.AnalyzeSlop(string(in), opts)

	out := output{TotalFindings: len(report.Findings)}
	for _, f := range report.Findings {
		out.TotalOccurrences += f.Issue.Count
		out.Findings = append(out.Findings, finding{
			Kind:     string(f.Kind),
			Severity: string(f.Severity),
			Scope:    string(f.Scope),
			Count:    f.Issue.Count,
			Examples: f.Issue.Examples,
			Fix:      f.Issue.Instruction,
		})
	}

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	} else if out.TotalFindings == 0 {
		fmt.Println("clean")
	} else {
		fmt.Printf("%d tell type(s), %d occurrence(s)\n", out.TotalFindings, out.TotalOccurrences)
		for _, f := range out.Findings {
			fmt.Printf("- %s x%d: %v\n  fix: %s\n", f.Kind, f.Count, f.Examples, f.Fix)
		}
	}

	if *failOnFindings && out.TotalFindings > 0 {
		os.Exit(1)
	}
}
