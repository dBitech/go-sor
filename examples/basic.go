package main

import (
"fmt"
"log"
"os"

"github.com/dBiTech/go-sor/sor"
)

func main() {
if len(os.Args) != 2 {
fmt.Println("Usage: go run basic.go <sor-file>")
os.Exit(1)
}

filename := os.Args[1]

// Open the SOR file
file, err := os.Open(filename)
if err != nil {
log.Fatalf("Error opening file: %v", err)
}
defer file.Close()

// Parse the SOR file
sorFile, err := sor.Parse(file)
if err != nil {
log.Fatalf("Error parsing SOR file: %v", err)
}

fmt.Printf("=== SOR File Analysis ===\n")
fmt.Printf("File: %s\n\n", filename)

// Basic test information
fmt.Printf("Test Information:\n")
fmt.Printf("  Wavelength: %d nm\n", sorFile.GetWavelengthNm())
if sorFile.FixedParams != nil {
if len(sorFile.FixedParams.PulseWidthsUsed) > 0 {
fmt.Printf("  Pulse Width: %d ns\n", sorFile.FixedParams.PulseWidthsUsed[0])
}
fmt.Printf("  Number of Averages: %d\n", sorFile.FixedParams.NumberOfAverages)
}

// Equipment information
if sorFile.SupplierParams != nil {
fmt.Printf("\nEquipment:\n")
fmt.Printf("  Manufacturer: %s\n", sorFile.SupplierParams.SupplierName)
if sorFile.SupplierParams.OTDRMainframeID != "" {
fmt.Printf("  Mainframe ID: %s\n", sorFile.SupplierParams.OTDRMainframeID)
}
if sorFile.SupplierParams.OTDRMainframeSN != "" {
fmt.Printf("  Serial Number: %s\n", sorFile.SupplierParams.OTDRMainframeSN)
}
if sorFile.SupplierParams.SoftwareRevision != "" {
fmt.Printf("  Software: %s\n", sorFile.SupplierParams.SoftwareRevision)
}
}

// Span information
if sorFile.KeyEvents != nil {
spanLength := sorFile.TimeToDistance(sorFile.KeyEvents.LastEvent.TimeOfTravel) / 1000.0
fmt.Printf("\nFiber Span:\n")
fmt.Printf("  Length: %.3f km\n", spanLength)

// Key events
fmt.Printf("\nKey Events (%d total):\n", len(sorFile.KeyEvents.Events))
for i, event := range sorFile.KeyEvents.Events {
if i >= 5 { // Show only first 5 events
fmt.Printf("  ... and %d more events\n", len(sorFile.KeyEvents.Events)-5)
break
}

position := sorFile.TimeToDistance(event.TimeOfTravel) / 1000.0
loss := float64(event.EventLoss) / 1000.0
reflectance := float64(event.EventReflectance) / 1000.0

fmt.Printf("  Event %d: %.3f km, %.2f dB loss, %.2f dB reflectance\n",
event.EventNumber, position, loss, reflectance)
}
}

// Data points information
if sorFile.DataPoints != nil {
fmt.Printf("\nData Points: %d\n", sorFile.DataPoints.NumberOfDataPoints)
fmt.Printf("Scale Factors Used: %d\n", sorFile.DataPoints.TotalNumberScaleFactorsUsed)
}

fmt.Printf("\n=== SOR File Parsing Complete ===\n")
}
