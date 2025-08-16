package sor

import (
	"os"
	"testing"
)

func TestParseSORFile(t *testing.T) {
	data, err := os.ReadFile("testdata/example1-noyes-ofl280-fastreporter-save.sor")
	if err != nil {
		t.Fatalf("failed to read SOR file: %v", err)
	}

	// Debug: print first 128 bytes
	t.Logf("First 128 bytes:")
	for i := 0; i < 128 && i < len(data); i += 16 {
		end := i + 16
		if end > len(data) {
			end = len(data)
		}
		t.Logf("%04X: % X", i, data[i:end])
	}

	f, err := os.Open("testdata/example1-noyes-ofl280-fastreporter-save.sor")
	if err != nil {
		t.Fatalf("failed to open SOR file: %v", err)
	}
	defer f.Close()

	sorFile, err := Parse(f)
	if err != nil {
		t.Errorf("Parse failed: %v", err)
		return
	}
	if sorFile == nil {
		t.Error("Expected non-nil SORFile")
		return
	}

	// Test that we parsed the map correctly
	if len(sorFile.Map.BlockInfo) == 0 {
		t.Error("Expected block info in map")
	}

	// Print some basic info for debugging
	t.Logf("Parsed %d blocks", len(sorFile.Map.BlockInfo))
	for _, blockInfo := range sorFile.Map.BlockInfo {
		t.Logf("Block: %s, Revision: %d, Size: %d", blockInfo.Identifier, blockInfo.RevisionNumber, blockInfo.Size)
	}
}
