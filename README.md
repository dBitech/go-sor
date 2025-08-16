# Go SOR File Parser

A Go library for parsing SOR (Bellcore OTDR interchange format) files. This library focuses purely on parsing SOR files according to the Telcordia SR-4731 specification and providing access to the structured data.

## Overview

SOR (Structured OTDR Records) files are the industry standard format for storing OTDR test results. This Go library provides comprehensive parsing capabilities for all major SOR file blocks and data structures.

## Features

- **Complete SOR File Parsing**: Parses all major SOR file blocks according to the Telcordia SR-4731 specification
  - Map Block (file layout information)
  - General Parameters (test details)
  - Supplier Parameters (OTDR equipment information)  
  - Fixed Parameters (trace configuration)
  - Key Events (fiber events detected by OTDR)
  - Data Points (measurement data)
  - Proprietary Blocks (vendor-specific data)

- **Data Access**: Clean Go structs and methods for accessing parsed data
- **Physics Calculations**: Accurate time-to-distance conversions using fiber group index
- **Type Safety**: Proper Go types for all SOR data structures
- **Error Handling**: Comprehensive error reporting for parsing issues

## Installation

```bash
go get github.com/dBiTech/go-sor
```

## Usage

### Basic Usage

```go
package main

import (
    "fmt"
    "log"
    "github.com/dBiTech/go-sor/sor"
)

func main() {
    // Parse a SOR file
    sorFile, err := sor.ParseFile("test.sor")
    if err != nil {
        log.Fatal(err)
    }

    // Access basic information
    fmt.Printf("Test wavelength: %d nm\n", sorFile.GetWavelengthNm())
    fmt.Printf("Pulse width: %d ns\n", sorFile.GetPulseWidthNs())
    fmt.Printf("Number of averages: %d\n", sorFile.GetNumberOfAverages())
    
    // Calculate span length
    spanLength := sorFile.TimeToDistance(sorFile.KeyEvents.LastEvent.TimeOfTravel) / 1000.0
    fmt.Printf("Span length: %.3f km\n", spanLength)
}
```

### Working with Key Events

```go
// Access key events
for _, event := range sorFile.KeyEvents.Events {
    position := sorFile.TimeToDistance(event.TimeOfTravel) / 1000.0 // km
    loss := float64(event.EventLoss) / 1000.0 // dB
    reflectance := float64(event.EventReflectance) / 1000.0 // dB
    
    fmt.Printf("Event %d at %.3f km: %.2f dB loss, %.2f dB reflectance\n", 
        event.EventNumber, position, loss, reflectance)
}
```

### Accessing Test Parameters

```go
// Test configuration
fmt.Printf("Range: %.1f km\n", float64(sorFile.FixedParameters.AcquisitionRange)/1000.0)
fmt.Printf("Pulse width: %d ns\n", sorFile.FixedParameters.PulseWidthNs)
fmt.Printf("Wavelength: %d nm\n", sorFile.FixedParameters.WavelengthNm)

// Equipment information
fmt.Printf("Manufacturer: %s\n", sorFile.SupplierParameters.SupplierName)
fmt.Printf("OTDR Model: %s\n", sorFile.SupplierParameters.OTDRName)
fmt.Printf("Serial Number: %s\n", sorFile.SupplierParameters.SerialNumber)
```

### Working with Data Points

```go
// Access measurement data points
for i, dataPoint := range sorFile.DataPoints.Data {
    distance := sorFile.IndexToDistance(i) / 1000.0 // km
    power := float64(dataPoint) / 1000.0 // dB
    
    fmt.Printf("%.6f km: %.3f dB\n", distance, power)
}
```

## Data Structures

The library provides these main data structures:

- `sor.SORFile` - Root structure containing all parsed data
- `sor.MapBlock` - File structure and block layout
- `sor.GeneralParameters` - Test information and timestamps  
- `sor.SupplierParameters` - OTDR equipment details
- `sor.FixedParameters` - Test configuration
- `sor.KeyEvents` - Fiber events detected by OTDR
- `sor.DataPoints` - Measurement data array

## Helper Methods

The library includes helpful methods for data conversion:

- `TimeToDistance(time)` - Convert time to distance using group index
- `IndexToDistance(index)` - Convert data point index to distance
- `GetWavelengthNm()` - Get test wavelength in nanometers
- `GetPulseWidthNs()` - Get pulse width in nanoseconds
- `GetNumberOfAverages()` - Get averaging count

## Supported Equipment

Tested with SOR files from:
- Noyes OFL280 OTDRs
- EXFO test equipment
- Anritsu Access Master OTDRs  
- Other SOR-compliant OTDR equipment

## Testing

Run tests with:
```bash
go test ./...
```

Test data includes real SOR files from various OTDR manufacturers.

## Technical Details

- **Binary Format**: Handles little-endian encoding and null-terminated strings
- **Block Structure**: Map-based parsing with proper block validation
- **Scaling Factors**: Correctly applies scaling to measurements and distances
- **Group Index**: Uses fiber group index for accurate physics calculations
- **Error Handling**: Detailed error messages for parsing failures

## Related Projects

For analysis and reporting capabilities, see:
- [otdr-analyzer](https://github.com/dBiTech/otdr-analyzer) - Analysis and reporting tool that uses this library

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## References

- Telcordia SR-4731: OTDR Interchange Format specification
- Bellcore GR-196-CORE: Generic Requirements for Optical Time Domain Reflectometer (OTDR) Equipment
