package main

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	lookScan     = "scan"
	lookCapture  = "capture"
	lookSettle   = 500 * time.Millisecond
	idleStatus   = "idle"
	closedStatus = "closed"
)

type batchRun struct {
	status   string
	finished bool
}

func (r batchRun) succeeded() bool {
	return r.finished && r.status == idleStatus
}

func (r batchRun) failed() bool {
	return r.finished && r.status != idleStatus && r.status != closedStatus
}

func (r batchRun) looks(mode string) bool {
	if r.failed() {
		return true
	}
	return r.succeeded() && mode != ""
}

type screenLook struct {
	serial string
	mode   string
	images []string
	locale string
}

func (f features) validLook(mode string) error {
	if mode == "" || mode == lookCapture {
		return nil
	}
	if !f.Scan {
		return fmt.Errorf("look is %s, got %q", lookCapture, mode)
	}
	if mode == lookScan {
		return nil
	}
	return fmt.Errorf("look is %s or %s, got %q", lookScan, lookCapture, mode)
}

func lookFor(serial string, mode string, chains [][]landmarkInput) screenLook {
	return screenLook{
		serial: serial,
		mode:   mode,
		images: chainImages(chains),
		locale: chainLocale(chains),
	}
}

func stepChains(steps []stepInput) [][]landmarkInput {
	chains := make([][]landmarkInput, 0, len(steps))
	for _, step := range steps {
		if step.Event == typeTextEvent {
			continue
		}
		chains = append(chains, step.Landmarks)
	}
	return chains
}

func routeChains(steps []routeStep) [][]landmarkInput {
	chains := make([][]landmarkInput, 0, len(steps))
	for _, step := range steps {
		if step.Event == typeTextEvent {
			continue
		}
		chains = append(chains, step.Landmarks)
	}
	return chains
}

func chainImages(chains [][]landmarkInput) []string {
	images := []string{}
	for _, chain := range chains {
		for _, landmark := range chain {
			if landmark.Type != imageLandmark || slices.Contains(images, landmark.Value) {
				continue
			}
			images = append(images, landmark.Value)
		}
	}
	return images
}

func chainLocale(chains [][]landmarkInput) string {
	locale := ""
	for _, chain := range chains {
		for _, landmark := range chain {
			if landmark.Type == textLandmark && landmark.Locale != "" {
				locale = landmark.Locale
			}
		}
	}
	return locale
}

func (s *Server) batchResult(
	ctx context.Context,
	outcome string,
	run batchRun,
	look screenLook,
) *mcp.CallToolResult {
	if !run.looks(look.mode) {
		return textResult(outcome)
	}
	if run.succeeded() {
		err := sleepCtx(ctx, lookSettle)
		if err != nil {
			return textResult(outcome)
		}
	}
	text := outcome
	if s.scansAfter(run, look.mode) {
		text += "\n" + s.scanAfter(look)
	}
	result := textResult(text)
	if !s.capturesAfter(run, look.mode) {
		return result
	}
	return s.withCapture(result, look.serial)
}

func (s *Server) scansAfter(run batchRun, mode string) bool {
	if !s.features.Scan {
		return false
	}
	return run.failed() || mode == lookScan
}

func (s *Server) capturesAfter(run batchRun, mode string) bool {
	if mode == lookCapture {
		return true
	}
	return run.failed() && !s.features.Scan
}

func (s *Server) scanAfter(look screenLook) string {
	landmarks, err := s.api.scan(look.serial, look.images, look.locale)
	if err != nil {
		return "screen not scanned: " + err.Error()
	}
	return "screen now: " + formatLandmarks(landmarks, look.locale)
}

func (s *Server) withCapture(result *mcp.CallToolResult, serial string) *mcp.CallToolResult {
	content, err := s.captureContent(serial)
	if err != nil {
		note := &mcp.TextContent{Text: "screen not captured: " + err.Error()}
		result.Content = append(result.Content, note)
		return result
	}
	result.Content = append(result.Content, content...)
	return result
}

func (s *Server) routeLook(in runRouteInput) screenLook {
	if !s.features.Scan {
		return screenLook{serial: in.Serial, mode: in.Look}
	}
	route, err := s.api.getRoute(in.Name)
	if err != nil {
		return screenLook{serial: in.Serial, mode: in.Look, locale: in.ArgsLocale}
	}
	chains := routeChains(route.Steps)
	look := lookFor(in.Serial, in.Look, chains)
	if look.locale == "" {
		look.locale = in.ArgsLocale
	}
	return look
}
