package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const captureMimeType = "image/jpeg"

type scanInput struct {
	Serial string   `json:"serial,omitempty" jsonschema:"device serial"`
	Images []string `json:"images,omitempty" jsonschema:"library image names to look for"`
	Locale string   `json:"locale,omitempty" jsonschema:"Tesseract code for the OCR, default eng"`
}

func (s *Server) handleScan(
	ctx context.Context,
	req *mcp.CallToolRequest,
	in scanInput,
) (*mcp.CallToolResult, any, error) {
	serial, err := s.resolveSerial(in.Serial)
	if err != nil {
		return nil, nil, err
	}
	landmarks, err := s.api.scan(serial, in.Images, in.Locale)
	if err != nil {
		return nil, nil, err
	}
	return textResult(formatLandmarks(landmarks, in.Locale)), nil, nil
}

func formatLandmarks(landmarks []scanLandmark, requestedLocale string) string {
	locale := textLocale(landmarks, requestedLocale)
	kept, dropped := confidentLandmarks(landmarks)
	if len(kept) == 0 {
		return fmt.Sprintf("no landmarks found (text locale %s%s)", locale, droppedNote(dropped))
	}

	var lines strings.Builder
	fmt.Fprintf(
		&lines,
		"%d landmarks in reading order, text locale %s%s; columns: type left,top,right,bottom value",
		len(kept), locale, droppedNote(dropped),
	)
	for _, landmark := range kept {
		rect := landmark.Rectangle
		fmt.Fprintf(
			&lines,
			"\n%s %d,%d,%d,%d %s",
			landmark.Type,
			screenCoord(rect.LeftX), screenCoord(rect.TopY), screenCoord(rect.RightX), screenCoord(rect.BottomY),
			landmark.Value,
		)
	}
	return lines.String()
}

func confidentLandmarks(landmarks []scanLandmark) ([]scanLandmark, int) {
	kept := make([]scanLandmark, 0, len(landmarks))
	dropped := 0
	for _, landmark := range landmarks {
		if lowConfidence(landmark) {
			dropped++
			continue
		}
		kept = append(kept, landmark)
	}
	return kept, dropped
}

func lowConfidence(landmark scanLandmark) bool {
	if landmark.Type != "text" || landmark.Confidence == nil {
		return false
	}
	return *landmark.Confidence < scanMinConfidence
}

func droppedNote(dropped int) string {
	if dropped == 0 {
		return ""
	}
	return fmt.Sprintf(", %d text entries below confidence %d dropped", dropped, scanMinConfidence)
}

func textLocale(landmarks []scanLandmark, requestedLocale string) string {
	for _, landmark := range landmarks {
		if landmark.Locale != "" {
			return landmark.Locale
		}
	}
	if requestedLocale != "" {
		return requestedLocale
	}
	return "eng"
}

func (s *Server) handleCapture(
	ctx context.Context,
	req *mcp.CallToolRequest,
	in serialInput,
) (*mcp.CallToolResult, any, error) {
	serial, err := s.resolveSerial(in.Serial)
	if err != nil {
		return nil, nil, err
	}
	content, err := s.captureContent(serial)
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{Content: content}, nil, nil
}

func (s *Server) captureContent(serial string) ([]mcp.Content, error) {
	frame, err := s.api.capture(serial)
	if err != nil {
		return nil, err
	}
	data, size, err := shrinkCapture(frame)
	if err != nil {
		return nil, err
	}
	text := fmt.Sprintf("screen %dx%d pixels, same coordinates as scan", size.X, size.Y)
	content := []mcp.Content{
		&mcp.TextContent{Text: text},
		&mcp.ImageContent{Data: data, MIMEType: captureMimeType},
	}
	return content, nil
}
