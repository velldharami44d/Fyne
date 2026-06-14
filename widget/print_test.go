package widget

import (
	"os"
	"testing"
)

func TestPrintFiles(t *testing.T) {
	tableGo, err := os.ReadFile("table.go")
	if err != nil {
		t.Fatal(err)
	}
	tableTestGo, err := os.ReadFile("table_test.go")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("--- table.go ---\n%s\n--- table_test.go ---\n%s", string(tableGo), string(tableTestGo))
	t.FailNow()
}
