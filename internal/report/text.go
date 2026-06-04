package report

import (
	"fmt"
	"strings"

	"github.com/k0styanpro/depscout/internal/model"
)

func RenderText(report model.Report) string {
	var b strings.Builder
	b.WriteString("Dependency Health Report\n\n")
	for _, finding := range report.Modules {
		fmt.Fprintf(&b, "%-5s %s %s\n", strings.ToUpper(string(finding.Risk)), finding.Module.Path, finding.Module.Version)
		if finding.Summary != "" {
			fmt.Fprintf(&b, "      %s\n", finding.Summary)
		}
		for _, evidence := range finding.Evidence {
			fmt.Fprintf(&b, "      %s: %s\n", evidence.Code, evidence.Detail)
		}
		for _, path := range finding.Paths {
			fmt.Fprintf(&b, "      Used by: %s\n", path)
		}
		b.WriteString("\n")
	}
	return b.String()
}
