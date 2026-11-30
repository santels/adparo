package generate

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestGenerateRejectsEmptyTemplateFlag(t *testing.T) {
	root := &cobra.Command{Use: "adparo", SilenceErrors: true, SilenceUsage: true}
	root.PersistentFlags().String("root", t.TempDir(), "")
	root.AddCommand(NewCommand())
	root.SetArgs([]string{"generate", "--application", "sample", "--template="})

	err := root.Execute()
	if err == nil || !strings.Contains(err.Error(), "--template requires a filename") {
		t.Fatalf("error = %v, want an error explaining that --template requires a filename", err)
	}
}
