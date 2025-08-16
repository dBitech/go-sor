package sor

import (
	"os"
	"testing"
)

func TestParseSORFileDetailed(t *testing.T) {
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

	// Test Map block
	t.Logf("Map block: Revision %d, Block Size %d, Block Count %d",
		sorFile.Map.RevisionNumber, sorFile.Map.BlockSize, sorFile.Map.BlockCount)

	if sorFile.Map.RevisionNumber != 200 {
		t.Errorf("Expected revision 200, got %d", sorFile.Map.RevisionNumber)
	}

	// Test General Parameters
	if sorFile.GeneralParams == nil {
		t.Error("Expected GeneralParams to be parsed")
	} else {
		t.Logf("GeneralParams - Language: '%s', Wavelength: %d nm",
			sorFile.GeneralParams.LanguageCode, sorFile.GeneralParams.NominalWavelength)

		if sorFile.GeneralParams.NominalWavelength == 0 {
			t.Error("Expected non-zero wavelength")
		}
	}

	// Test Supplier Parameters
	if sorFile.SupplierParams == nil {
		t.Error("Expected SupplierParams to be parsed")
	} else {
		t.Logf("SupplierParams - Supplier: '%s', OTDR: '%s'",
			sorFile.SupplierParams.SupplierName, sorFile.SupplierParams.OTDRMainframeID)

		if sorFile.SupplierParams.SupplierName == "" {
			t.Error("Expected non-empty supplier name")
		}
	}

	// Test Fixed Parameters
	if sorFile.FixedParams == nil {
		t.Error("Expected FixedParams to be parsed")
	} else {
		t.Logf("FixedParams - Timestamp: %d, Wavelength: %d nm, Pulse Widths: %v",
			sorFile.FixedParams.DateTimeStamp, sorFile.FixedParams.ActualWavelength, sorFile.FixedParams.PulseWidthsUsed)

		if sorFile.FixedParams.DateTimeStamp == 0 {
			t.Error("Expected non-zero timestamp")
		}
	}

	// Test Key Events
	if sorFile.KeyEvents == nil {
		t.Error("Expected KeyEvents to be parsed")
	} else {
		t.Logf("KeyEvents - Number of events: %d", sorFile.KeyEvents.NumberOfKeyEvents)

		if sorFile.KeyEvents.NumberOfKeyEvents == 0 {
			t.Error("Expected non-zero number of key events")
		}
	}

	// Test Data Points
	if sorFile.DataPoints == nil {
		t.Error("Expected DataPoints to be parsed")
	} else {
		t.Logf("DataPoints - Number of points: %d, Scale factors: %d",
			sorFile.DataPoints.NumberOfDataPoints, sorFile.DataPoints.TotalNumberScaleFactorsUsed)

		if sorFile.DataPoints.NumberOfDataPoints == 0 {
			t.Error("Expected non-zero number of data points")
		}
	}

	// Test Proprietary Blocks
	t.Logf("Proprietary blocks: %d", len(sorFile.ProprietaryBlocks))
	for i, block := range sorFile.ProprietaryBlocks {
		t.Logf("Proprietary block %d: '%s' (%d bytes)", i, block.Header, len(block.Data))
	}
}
