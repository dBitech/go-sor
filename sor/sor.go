// Package sor provides functions to parse and generate SOR (Bellcore OTDR interchange format, Telcordia SR-4731) files.
//
// SOR files are used for OTDR test data storage and exchange in fiber optic network characterization.
//
// # Usage
//
// The primary entry point is Parse(io.Reader), which parses a SOR file from any stream (file, network, memory, etc):
//
//	f, err := os.Open("trace.sor")
//	if err != nil { /* handle error */ }
//	defer f.Close()
//	sorFile, err := sor.Parse(f)
//
// For network sources (e.g. HTTP POST):
//
//	resp, err := http.Get(url)
//	if err != nil { /* handle error */ }
//	defer resp.Body.Close()
//	sorFile, err := sor.Parse(resp.Body)
//
// ParseFile is a convenience wrapper for local files.
package sor

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// SORFile represents the parsed contents of a SOR (SR-4731) file.
// It contains all standard and vendor-specific blocks.
type SORFile struct {
	Map               MapBlock           // Map of all blocks in the file
	GeneralParams     *GeneralParams     // General parameters block
	SupplierParams    *SupplierParams    // Supplier parameters block
	FixedParams       *FixedParams       // Fixed parameters block
	KeyEvents         *KeyEventsBlock    // Key events block
	DataPoints        *DataPointsBlock   // Data points block
	ProprietaryBlocks []ProprietaryBlock // Vendor-specific blocks
}

// BlockInfo contains information about a specific block in the SOR file.
type BlockInfo struct {
	Identifier     string // Block identifier (e.g. "GenParams")
	RevisionNumber uint16 // Block revision number
	Size           int32  // Block size in bytes
}

// MapBlock acts as a map to the file's contents, listing all blocks present.
type MapBlock struct {
	RevisionNumber uint16      // Map block revision
	BlockSize      int32       // Map block size
	BlockCount     int16       // Number of blocks
	BlockInfo      []BlockInfo // Information about each block
}

// GeneralParams represents the General Parameters block of a SOR file.
type GeneralParams struct {
	LanguageCode        string
	CableID             string
	FiberID             string
	FiberType           int16
	NominalWavelength   int16
	OriginatingLocation string
	TerminatingLocation string
	CableCode           string
	CurrentDataFlag     string
	UserOffset          int32
	UserOffsetDistance  int32
	Operator            string
	Comment             string
}

// SupplierParams represents the Supplier Parameters block of a SOR file.
type SupplierParams struct {
	SupplierName     string
	OTDRMainframeID  string
	OTDRMainframeSN  string
	OpticalModuleID  string
	OpticalModuleSN  string
	SoftwareRevision string
	Other            string
}

// FixedParams represents the Fixed Parameters block of a SOR file.
type FixedParams struct {
	DateTimeStamp                 uint32
	UnitsOfDistance               string
	ActualWavelength              int16
	AcquisitionOffset             int32
	AcquisitionOffsetDistance     int32
	TotalNPulseWidthsUsed         int16
	PulseWidthsUsed               []int16
	DataSpacing                   []int32
	NDataPointsForPulseWidthsUsed []int32
	GroupIndex                    int32
	BackscatterCoefficient        int16
	NumberOfAverages              int32
	AveragingTime                 uint16
	AcquisitionRange              int32
	AcquisitionRangeDistance      int32
	FrontPanelOffset              int32
	NoiseFloorLevel               uint16
	NoiseFloorScaleFactor         uint16
	PowerOffsetFirstPoint         uint16
	LossThreshold                 uint16
	ReflectanceThreshold          uint16
	EndOfFiberThreshold           uint16
	TraceType                     string
	WindowCoordinate1             int32
	WindowCoordinate2             int32
	WindowCoordinate3             int32
	WindowCoordinate4             int32
}

// KeyEvent represents a single key event in the KeyEvents block.
type KeyEvent struct {
	EventNumber           uint16
	TimeOfTravel          int32
	Slope                 int16
	SpliceOrConnectorLoss int16
	EventLoss             int16 // Changed from uint32 to int16
	EventReflectance      int32
	EventCode             string
	LossThreshold         uint32
	ReflectanceThreshold  int32
	EndOfPreviousEvent    int32
	StartOfCurrentEvent   int32
	EndOfCurrentEvent     int32
	StartOfNextEvent      int32
	PeakPoint             uint32
	Comments              string
}

// LastKeyEvent represents the final key event with a different structure.
type LastKeyEvent struct {
	EventNumber              uint16
	TimeOfTravel             int32
	Slope                    int16
	SpliceOrConnectorLoss    int16
	EventLoss                int16 // Changed from uint32 to int16
	EventReflectance         int32
	EventCode                string
	LossThreshold            uint32
	ReflectanceThreshold     int32
	EndOfPreviousEvent       int32
	StartOfCurrentEvent      int32
	EndOfCurrentEvent        int32
	StartOfNextEvent         int32
	PeakPoint                uint32
	Comments                 string
	EndToEndLoss             int32 // Changed from uint32 to int32
	EndToEndMarker1          int32
	EndToEndMarker2          int32
	OpticalReturnLoss        uint16
	OpticalReturnLossMarker1 int32
	OpticalReturnLossMarker2 int32
}

// KeyEventsBlock represents the KeyEvents block, containing all key events.
type KeyEventsBlock struct {
	NumberOfKeyEvents uint16
	Events            []KeyEvent
	LastEvent         LastKeyEvent
}

// DataPointsAtScaleFactor represents data points at a specific scale factor.
type DataPointsAtScaleFactor struct {
	NPoints     int32
	ScaleFactor int16
	Data        []uint16
}

// DataPointsBlock represents the DataPoints block, containing all measured data.
type DataPointsBlock struct {
	NumberOfDataPoints          int32
	TotalNumberScaleFactorsUsed int16
	ScaleFactors                []DataPointsAtScaleFactor
}

// ProprietaryBlock represents a vendor-specific (proprietary) block in the SOR file.
type ProprietaryBlock struct {
	Header string
	Data   []byte
}

// Parse parses a SOR file from the given io.Reader.
//
// The caller is responsible for opening and closing the stream.
// This allows parsing from files, network streams, or in-memory buffers.
//
// Returns a parsed SORFile or an error.
func Parse(r io.Reader) (*SORFile, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("failed to read SOR file: %w", err)
	}

	if len(data) < 10 {
		return nil, errors.New("SOR file too short")
	}

	// Parse the Map block first
	mapBlock, err := parseMapBlock(data)
	if err != nil {
		return nil, fmt.Errorf("failed to parse map block: %w", err)
	}

	sorFile := &SORFile{
		Map: *mapBlock,
	}

	// Parse each block based on the map
	for _, blockInfo := range mapBlock.BlockInfo {
		blockData, err := extractBlockData(data, blockInfo.Identifier)
		if err != nil {
			fmt.Printf("Warning: failed to extract block %s: %v\n", blockInfo.Identifier, err)
			continue
		}

		switch blockInfo.Identifier {
		case "GenParams":
			genParams, err := parseGeneralParamsBlock(blockData)
			if err != nil {
				return nil, fmt.Errorf("failed to parse GenParams: %w", err)
			}
			sorFile.GeneralParams = genParams
		case "SupParams":
			supParams, err := parseSupplierParamsBlock(blockData)
			if err != nil {
				return nil, fmt.Errorf("failed to parse SupParams: %w", err)
			}
			sorFile.SupplierParams = supParams
		case "FxdParams":
			fxdParams, err := parseFixedParamsBlock(blockData)
			if err != nil {
				return nil, fmt.Errorf("failed to parse FxdParams: %w", err)
			}
			sorFile.FixedParams = fxdParams
		case "KeyEvents":
			keyEvents, err := parseKeyEventsBlock(blockData)
			if err != nil {
				return nil, fmt.Errorf("failed to parse KeyEvents: %w", err)
			}
			sorFile.KeyEvents = keyEvents
		case "DataPts":
			dataPoints, err := parseDataPointsBlock(blockData)
			if err != nil {
				return nil, fmt.Errorf("failed to parse DataPts: %w", err)
			}
			sorFile.DataPoints = dataPoints
		case "Cksum":
			// Skip checksum block for now
		default:
			// Handle as proprietary block
			propBlock := ProprietaryBlock{
				Header: blockInfo.Identifier,
				Data:   blockData,
			}
			sorFile.ProprietaryBlocks = append(sorFile.ProprietaryBlocks, propBlock)
		}
	}

	return sorFile, nil
}

// Generate writes the SOR file to the given io.Writer.
// Not yet implemented.
func (s *SORFile) Generate(w io.Writer) error {
	// TODO: Implement SOR generation logic according to SR-4731 spec
	return errors.New("SOR generation not implemented yet")
}

// ParseFile opens a file and parses it as a SOR file.
//
// This is a convenience wrapper around Parse. For most use cases, prefer Parse with your own io.Reader.
// Returns a parsed SORFile or an error.
func ParseFile(filename string) (*SORFile, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %s: %w", filename, err)
	}
	defer file.Close()
	return Parse(file)
}

// parseMapBlock parses the map block of the SOR file
func parseMapBlock(data []byte) (*MapBlock, error) {
	if len(data) < 4 || string(data[:3]) != "Map" {
		return nil, errors.New("invalid SOR file: missing Map header")
	}

	offset := 4 // Skip "Map\0"

	if offset+6 > len(data) {
		return nil, errors.New("map block too short")
	}

	revisionNumber := binary.LittleEndian.Uint16(data[offset : offset+2])
	offset += 2
	blockSize := int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
	offset += 4
	blockCount := int16(binary.LittleEndian.Uint16(data[offset : offset+2]))
	offset += 2

	// Parse block info entries
	var blockInfo []BlockInfo
	blocksToRead := int(blockCount - 1) // Subtract 1 for the map block itself

	for i := 0; i < blocksToRead && offset < len(data); i++ {
		// Parse null-terminated identifier
		nameEnd := bytes.IndexByte(data[offset:], 0)
		if nameEnd == -1 {
			break
		}
		identifier := string(data[offset : offset+nameEnd])
		offset += nameEnd + 1

		if offset+6 > len(data) {
			break
		}

		revNum := binary.LittleEndian.Uint16(data[offset : offset+2])
		offset += 2
		size := int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
		offset += 4

		blockInfo = append(blockInfo, BlockInfo{
			Identifier:     identifier,
			RevisionNumber: revNum,
			Size:           size,
		})
	}

	return &MapBlock{
		RevisionNumber: revisionNumber,
		BlockSize:      blockSize,
		BlockCount:     blockCount,
		BlockInfo:      blockInfo,
	}, nil
}

// extractBlockData extracts the data for a specific block using the map
func extractBlockData(data []byte, identifier string) ([]byte, error) {
	mapBlock, err := parseMapBlock(data)
	if err != nil {
		return nil, err
	}

	offset := int(mapBlock.BlockSize)

	for _, blockInfo := range mapBlock.BlockInfo {
		if blockInfo.Identifier == identifier {
			end := offset + int(blockInfo.Size)
			if end > len(data) {
				return nil, fmt.Errorf("block %s extends beyond file end", identifier)
			}
			return data[offset:end], nil
		}
		offset += int(blockInfo.Size)
	}

	return nil, fmt.Errorf("block %s not found", identifier)
}

// parseGeneralParamsBlock parses the General Parameters block
func parseGeneralParamsBlock(data []byte) (*GeneralParams, error) {
	if len(data) < 10 {
		return nil, errors.New("GeneralParams block too short")
	}

	offset := 0
	// Skip block header
	headerEnd := bytes.IndexByte(data[offset:], 0)
	if headerEnd == -1 {
		return nil, errors.New("invalid GeneralParams block header")
	}
	offset += headerEnd + 1

	params := &GeneralParams{}

	// Parse 2-byte language code
	if offset+2 <= len(data) {
		params.LanguageCode = strings.TrimRight(string(data[offset:offset+2]), "\x00")
		offset += 2
	}

	// Parse null-terminated strings
	if cableID, newOffset := parseNullTerminatedString(data, offset); newOffset > offset {
		params.CableID = cableID
		offset = newOffset
	}

	if fiberID, newOffset := parseNullTerminatedString(data, offset); newOffset > offset {
		params.FiberID = fiberID
		offset = newOffset
	}

	// Parse integers
	if offset+2 <= len(data) {
		params.FiberType = int16(binary.LittleEndian.Uint16(data[offset : offset+2]))
		offset += 2
	}

	if offset+2 <= len(data) {
		params.NominalWavelength = int16(binary.LittleEndian.Uint16(data[offset : offset+2]))
		offset += 2
	}

	// Parse more null-terminated strings
	if origLoc, newOffset := parseNullTerminatedString(data, offset); newOffset > offset {
		params.OriginatingLocation = origLoc
		offset = newOffset
	}

	if termLoc, newOffset := parseNullTerminatedString(data, offset); newOffset > offset {
		params.TerminatingLocation = termLoc
		offset = newOffset
	}

	if cableCode, newOffset := parseNullTerminatedString(data, offset); newOffset > offset {
		params.CableCode = cableCode
		offset = newOffset
	}

	// Parse 2-byte current data flag
	if offset+2 <= len(data) {
		params.CurrentDataFlag = strings.TrimRight(string(data[offset:offset+2]), "\x00")
		offset += 2
	}

	// Parse more integers
	if offset+4 <= len(data) {
		params.UserOffset = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
		offset += 4
	}

	if offset+4 <= len(data) {
		params.UserOffsetDistance = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
		offset += 4
	}

	// Parse operator and comment
	if operator, newOffset := parseNullTerminatedString(data, offset); newOffset > offset {
		params.Operator = operator
		offset = newOffset
	}

	if comment, newOffset := parseNullTerminatedString(data, offset); newOffset > offset {
		params.Comment = comment
	}

	return params, nil
}

// parseSupplierParamsBlock parses the Supplier Parameters block
func parseSupplierParamsBlock(data []byte) (*SupplierParams, error) {
	if len(data) < 10 {
		return nil, errors.New("SupplierParams block too short")
	}

	offset := 0
	// Skip block header
	headerEnd := bytes.IndexByte(data[offset:], 0)
	if headerEnd == -1 {
		return nil, errors.New("invalid SupplierParams block header")
	}
	offset += headerEnd + 1

	params := &SupplierParams{}

	// Parse null-terminated strings
	if supplierName, newOffset := parseNullTerminatedString(data, offset); newOffset > offset {
		params.SupplierName = supplierName
		offset = newOffset
	}

	if otdrMainframeID, newOffset := parseNullTerminatedString(data, offset); newOffset > offset {
		params.OTDRMainframeID = otdrMainframeID
		offset = newOffset
	}

	if otdrMainframeSN, newOffset := parseNullTerminatedString(data, offset); newOffset > offset {
		params.OTDRMainframeSN = otdrMainframeSN
		offset = newOffset
	}

	if opticalModuleID, newOffset := parseNullTerminatedString(data, offset); newOffset > offset {
		params.OpticalModuleID = opticalModuleID
		offset = newOffset
	}

	if opticalModuleSN, newOffset := parseNullTerminatedString(data, offset); newOffset > offset {
		params.OpticalModuleSN = opticalModuleSN
		offset = newOffset
	}

	if softwareRevision, newOffset := parseNullTerminatedString(data, offset); newOffset > offset {
		params.SoftwareRevision = softwareRevision
		offset = newOffset
	}

	if other, newOffset := parseNullTerminatedString(data, offset); newOffset > offset {
		params.Other = other
	}

	return params, nil
}

// parseFixedParamsBlock parses the Fixed Parameters block
func parseFixedParamsBlock(data []byte) (*FixedParams, error) {
	if len(data) < 20 {
		return nil, errors.New("FixedParams block too short")
	}

	offset := 0
	// Skip block header
	headerEnd := bytes.IndexByte(data[offset:], 0)
	if headerEnd == -1 {
		return nil, errors.New("invalid FixedParams block header")
	}
	offset += headerEnd + 1

	params := &FixedParams{}

	// Parse timestamp
	if offset+4 <= len(data) {
		params.DateTimeStamp = binary.LittleEndian.Uint32(data[offset : offset+4])
		offset += 4
	}

	// Parse 2-byte units of distance
	if offset+2 <= len(data) {
		params.UnitsOfDistance = strings.TrimRight(string(data[offset:offset+2]), "\x00")
		offset += 2
	}

	// Parse more fields
	if offset+2 <= len(data) {
		params.ActualWavelength = int16(binary.LittleEndian.Uint16(data[offset : offset+2]))
		offset += 2
	}

	if offset+4 <= len(data) {
		params.AcquisitionOffset = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
		offset += 4
	}

	if offset+4 <= len(data) {
		params.AcquisitionOffsetDistance = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
		offset += 4
	}

	if offset+2 <= len(data) {
		params.TotalNPulseWidthsUsed = int16(binary.LittleEndian.Uint16(data[offset : offset+2]))
		offset += 2
	}

	// Parse pulse widths array
	pulseWidthCount := int(params.TotalNPulseWidthsUsed)
	for i := 0; i < pulseWidthCount && offset+2 <= len(data); i++ {
		pulseWidth := int16(binary.LittleEndian.Uint16(data[offset : offset+2]))
		params.PulseWidthsUsed = append(params.PulseWidthsUsed, pulseWidth)
		offset += 2
	}

	// Parse data spacing array
	for i := 0; i < pulseWidthCount && offset+4 <= len(data); i++ {
		dataSpacing := int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
		params.DataSpacing = append(params.DataSpacing, dataSpacing)
		offset += 4
	}

	// Parse n data points array
	for i := 0; i < pulseWidthCount && offset+4 <= len(data); i++ {
		nDataPoints := int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
		params.NDataPointsForPulseWidthsUsed = append(params.NDataPointsForPulseWidthsUsed, nDataPoints)
		offset += 4
	}

	// Parse remaining fields
	if offset+4 <= len(data) {
		params.GroupIndex = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
		offset += 4
	}

	if offset+2 <= len(data) {
		params.BackscatterCoefficient = int16(binary.LittleEndian.Uint16(data[offset : offset+2]))
		offset += 2
	}

	if offset+4 <= len(data) {
		params.NumberOfAverages = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
		offset += 4
	}

	if offset+2 <= len(data) {
		params.AveragingTime = binary.LittleEndian.Uint16(data[offset : offset+2])
		offset += 2
	}

	// Parse more fields as needed...
	// The full implementation would continue with all remaining fields

	return params, nil
}

// parseKeyEventsBlock parses the Key Events block
func parseKeyEventsBlock(data []byte) (*KeyEventsBlock, error) {
	if len(data) < 10 {
		return nil, errors.New("KeyEvents block too short")
	}

	offset := 0
	// Skip block header
	headerEnd := bytes.IndexByte(data[offset:], 0)
	if headerEnd == -1 {
		return nil, errors.New("invalid KeyEvents block header")
	}
	offset += headerEnd + 1

	keyEvents := &KeyEventsBlock{}

	// Parse number of key events
	if offset+2 <= len(data) {
		keyEvents.NumberOfKeyEvents = binary.LittleEndian.Uint16(data[offset : offset+2])
		offset += 2
	}

	// Parse individual key events
	for i := 0; i < int(keyEvents.NumberOfKeyEvents)-1; i++ {
		event := KeyEvent{}

		// Parse event number (2 bytes)
		if offset+2 <= len(data) {
			event.EventNumber = binary.LittleEndian.Uint16(data[offset : offset+2])
			offset += 2
		}

		// Parse event propagation time (4 bytes) - time from front panel to event in 100ps units
		if offset+4 <= len(data) {
			event.TimeOfTravel = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
			offset += 4
		}

		// Parse attenuation coefficient lead-in fiber (2 bytes)
		if offset+2 <= len(data) {
			event.Slope = int16(binary.LittleEndian.Uint16(data[offset : offset+2]))
			offset += 2
		}

		// Parse event loss (2 bytes) - loss in dB*1000 for the event
		if offset+2 <= len(data) {
			event.EventLoss = int16(binary.LittleEndian.Uint16(data[offset : offset+2]))
			offset += 2
		}

		// Parse event reflectance (4 bytes) - reflectance in -dB*1000
		if offset+4 <= len(data) {
			event.EventReflectance = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
			offset += 4
		}

		// Parse event code (6 bytes string)
		if offset+6 <= len(data) {
			event.EventCode = strings.TrimRight(string(data[offset:offset+6]), "\x00")
			offset += 6
		}

		// Parse loss measurement technique (2 bytes string)
		if offset+2 <= len(data) {
			offset += 2 // Skip for now
		}

		// Parse marker locations (5 x 4 bytes each = 20 bytes)
		if offset+20 <= len(data) {
			event.EndOfPreviousEvent = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
			offset += 4
			event.StartOfCurrentEvent = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
			offset += 4
			event.EndOfCurrentEvent = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
			offset += 4
			event.StartOfNextEvent = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
			offset += 4
			offset += 4 // Skip marker location 5
		}

		// Parse comment (null-terminated string)
		if offset < len(data) {
			comment, newOffset := parseNullTerminatedString(data, offset)
			event.Comments = comment
			offset = newOffset
		}

		keyEvents.Events = append(keyEvents.Events, event)
	}

	// Parse last key event (different structure with additional end-to-end fields)
	if offset < len(data) {
		lastEvent := LastKeyEvent{}

		// Parse basic event fields (same as regular event)
		if offset+2 <= len(data) {
			lastEvent.EventNumber = binary.LittleEndian.Uint16(data[offset : offset+2])
			offset += 2
		}

		if offset+4 <= len(data) {
			lastEvent.TimeOfTravel = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
			offset += 4
		}

		if offset+2 <= len(data) {
			lastEvent.Slope = int16(binary.LittleEndian.Uint16(data[offset : offset+2]))
			offset += 2
		}

		if offset+2 <= len(data) {
			lastEvent.EventLoss = int16(binary.LittleEndian.Uint16(data[offset : offset+2]))
			offset += 2
		}

		if offset+4 <= len(data) {
			lastEvent.EventReflectance = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
			offset += 4
		}

		if offset+6 <= len(data) {
			lastEvent.EventCode = strings.TrimRight(string(data[offset:offset+6]), "\x00")
			offset += 6
		}

		if offset+2 <= len(data) {
			offset += 2 // Skip loss measurement technique
		}

		// Parse marker locations (5 x 4 bytes)
		if offset+20 <= len(data) {
			lastEvent.EndOfPreviousEvent = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
			offset += 4
			lastEvent.StartOfCurrentEvent = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
			offset += 4
			lastEvent.EndOfCurrentEvent = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
			offset += 4
			lastEvent.StartOfNextEvent = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
			offset += 4
			offset += 4 // Skip marker location 5
		}

		// Parse comment
		if offset < len(data) {
			comment, newOffset := parseNullTerminatedString(data, offset)
			lastEvent.Comments = comment
			offset = newOffset
		}

		// Parse additional last event fields: end-to-end loss (4 bytes)
		if offset+4 <= len(data) {
			lastEvent.EndToEndLoss = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
			offset += 4
		}

		// Parse end-to-end marker positions (2 x 4 bytes)
		if offset+8 <= len(data) {
			lastEvent.EndToEndMarker1 = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
			offset += 4
			lastEvent.EndToEndMarker2 = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
			offset += 4
		}

		// Parse optical return loss (2 bytes)
		if offset+2 <= len(data) {
			lastEvent.OpticalReturnLoss = binary.LittleEndian.Uint16(data[offset : offset+2])
			offset += 2
		}

		// Parse optical return loss marker positions (2 x 4 bytes)
		if offset+8 <= len(data) {
			lastEvent.OpticalReturnLossMarker1 = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
			offset += 4
			lastEvent.OpticalReturnLossMarker2 = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
			offset += 4
		}

		keyEvents.LastEvent = lastEvent
	}

	return keyEvents, nil
}

// parseDataPointsBlock parses the Data Points block
func parseDataPointsBlock(data []byte) (*DataPointsBlock, error) {
	if len(data) < 10 {
		return nil, errors.New("DataPoints block too short")
	}

	offset := 0
	// Skip block header
	headerEnd := bytes.IndexByte(data[offset:], 0)
	if headerEnd == -1 {
		return nil, errors.New("invalid DataPoints block header")
	}
	offset += headerEnd + 1

	dataPoints := &DataPointsBlock{}

	// Parse number of data points
	if offset+4 <= len(data) {
		dataPoints.NumberOfDataPoints = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
		offset += 4
	}

	// Parse total number of scale factors used
	if offset+2 <= len(data) {
		dataPoints.TotalNumberScaleFactorsUsed = int16(binary.LittleEndian.Uint16(data[offset : offset+2]))
		offset += 2
	}

	// Parse scale factors
	for i := 0; i < int(dataPoints.TotalNumberScaleFactorsUsed); i++ {
		sf := DataPointsAtScaleFactor{}

		if offset+4 <= len(data) {
			sf.NPoints = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
			offset += 4
		}

		if offset+2 <= len(data) {
			sf.ScaleFactor = int16(binary.LittleEndian.Uint16(data[offset : offset+2]))
			offset += 2
		}

		// Parse data points
		for j := 0; j < int(sf.NPoints) && offset+2 <= len(data); j++ {
			point := binary.LittleEndian.Uint16(data[offset : offset+2])
			sf.Data = append(sf.Data, point)
			offset += 2
		}

		dataPoints.ScaleFactors = append(dataPoints.ScaleFactors, sf)
	}

	return dataPoints, nil
}

// parseNullTerminatedString parses a null-terminated string and returns the string and new offset
func parseNullTerminatedString(data []byte, offset int) (string, int) {
	if offset >= len(data) {
		return "", offset
	}

	nullPos := bytes.IndexByte(data[offset:], 0)
	if nullPos == -1 {
		return string(data[offset:]), len(data)
	}

	return string(data[offset : offset+nullPos]), offset + nullPos + 1
}

// Helper function to convert time to distance in meters
func (sf *SORFile) TimeToDistance(time int32) float64 {
	if sf.FixedParams == nil {
		return 0
	}

	// Time is in 100ps units, convert to seconds
	timeSeconds := float64(time) / 1e10

	// Use group index for speed of light calculation
	groupIndex := float64(sf.FixedParams.GroupIndex) / 100000.0
	if groupIndex == 0 {
		groupIndex = 1.468 // Default refractive index for optical fiber
	}

	speedOfLightInFiber := 299792458.0 / groupIndex
	return timeSeconds * speedOfLightInFiber
}

// GetWavelengthNm returns the actual wavelength in nanometers from the SOR file.
func (sf *SORFile) GetWavelengthNm() int {
	if sf.FixedParams == nil {
		return 0
	}
	// ActualWavelength is already in nm
	return int(sf.FixedParams.ActualWavelength)
}

// GetFrontPanelOffsetMeters returns the front panel offset in meters from the SOR file.
func (sf *SORFile) GetFrontPanelOffsetMeters() float64 {
	if sf.FixedParams == nil {
		return 0
	}
	return sf.TimeToDistance(sf.FixedParams.FrontPanelOffset)
}

// GetPulseWidthNs returns the pulse width in nanoseconds from the SOR file.
func (sf *SORFile) GetPulseWidthNs() int {
	if sf.FixedParams == nil || len(sf.FixedParams.PulseWidthsUsed) == 0 {
		return 0
	}
	return int(sf.FixedParams.PulseWidthsUsed[0])
}

// GetNumberOfAverages returns the number of averages from the SOR file.
func (sf *SORFile) GetNumberOfAverages() int {
	if sf.FixedParams == nil {
		return 0
	}
	return int(sf.FixedParams.NumberOfAverages)
}

// IndexToDistance converts a data point index to distance in meters.
func (sf *SORFile) IndexToDistance(index int) float64 {
	if sf.FixedParams == nil || sf.DataPoints == nil || len(sf.DataPoints.ScaleFactors) == 0 {
		return 0
	}

	// Use the first scale factor data (highest resolution)
	scaleFactorData := sf.DataPoints.ScaleFactors[0]

	// Calculate total range in meters using key events if available
	var totalRangeMeters float64

	if sf.KeyEvents != nil {
		// Use the last event to determine the span length
		totalRangeMeters = sf.TimeToDistance(sf.KeyEvents.LastEvent.TimeOfTravel)
	} else {
		// Fallback to acquisition range parameters
		totalRangeMeters = float64(sf.FixedParams.AcquisitionRangeDistance)
		if totalRangeMeters == 0 {
			// Another fallback using time to distance conversion
			totalRangeMeters = sf.TimeToDistance(sf.FixedParams.AcquisitionRange)
		}
	}

	// If we still don't have a valid range, return 0
	if totalRangeMeters == 0 || len(scaleFactorData.Data) == 0 {
		return 0
	}

	// Calculate distance per sample
	distancePerSample := totalRangeMeters / float64(len(scaleFactorData.Data))

	return float64(index) * distancePerSample
}
