package main

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	scanLook     = "scan"
	captureLook  = "capture"
	idleStatus   = "idle"
	closedStatus = "closed"
	lookSettle   = time.Second
	noLookFormat = "%s\nno look at the screen: %v"
)

type batchRun struct {
	status   string
	finished bool
}

type batchLook struct {
	serial string
	kind   string
	images []string
	locale string
}

func validLook(kind string) error {
	switch kind {
	case "", scanLook, captureLook:
		return nil
	}
	return fmt.Errorf("look is %s or %s, not %q", scanLook, captureLook, kind)
}

func (r batchRun) failed() bool {
	return r.finished && r.status != idleStatus && r.status != closedStatus
}

func (r batchRun) looks(kind string) bool {
	if r.failed() {
		return true
	}
	return r.finished && r.status == idleStatus && kind != ""
}

func stepChains(steps []stepInput) [][]landmarkInput {
	chains := make([][]landmarkInput, 0, len(steps))
	for _, step := range steps {
		if step.Event == typeTextEvent || len(step.Landmarks) == 0 {
			continue
		}
		chains = append(chains, step.Landmarks)
	}
	return chains
}

func lookFor(serial string, kind string, chains [][]landmarkInput) batchLook {
	look := batchLook{serial: serial, kind: kind}
	for _, chain := range chains {
		for _, landmark := range chain {
			look.add(landmark)
		}
	}
	return look
}

func (l *batchLook) add(landmark landmarkInput) {
	switch {
	case landmark.Type == imageLandmark && !slices.Contains(l.images, landmark.Value):
		l.images = append(l.images, landmark.Value)
	case landmark.Type == textLandmark && l.locale == "":
		l.locale = landmark.Locale
	}
}

func (s *Server) routeLook(in runRouteInput) batchLook {
	look := batchLook{serial: in.Serial, kind: in.Look}
	route, err := s.api.getRoute(in.Name)
	if err == nil {
		look = lookFor(in.Serial, in.Look, stepChains(routeSlice(route, in)))
	}
	if look.locale == "" {
		look.locale = in.ArgsLocale
	}
	return look
}

func routeSlice(route routeResponse, in runRouteInput) []stepInput {
	start := max(in.StartID, 1)
	toEnd := in.EndID < start
	steps := make([]stepInput, 0, len(route.Steps))
	for _, step := range route.Steps {
		pastEnd := !toEnd && step.ID > in.EndID
		if step.ID < start || pastEnd {
			continue
		}
		steps = append(steps, step.toInput())
	}
	return steps
}

func (s *Server) batchResult(
	ctx context.Context,
	outcome string,
	run batchRun,
	look batchLook,
) *mcp.CallToolResult {
	if !run.looks(look.kind) {
		return textResult(outcome)
	}
	if run.failed() {
		return s.scanResult(outcome, look)
	}
	if sleepCtx(ctx, lookSettle) != nil {
		return textResult(outcome)
	}
	if look.kind == captureLook {
		return s.captureResult(outcome, look)
	}
	return s.scanResult(outcome, look)
}

func (s *Server) scanResult(outcome string, look batchLook) *mcp.CallToolResult {
	landmarks, err := s.api.scan(look.serial, look.images, look.locale)
	if err != nil {
		return textResult(fmt.Sprintf(noLookFormat, outcome, err))
	}
	return textResult(outcome + "\n" + formatLandmarks(landmarks, look.locale))
}

func (s *Server) captureResult(outcome string, look batchLook) *mcp.CallToolResult {
	content, err := s.captureContent(look.serial)
	if err != nil {
		return textResult(fmt.Sprintf(noLookFormat, outcome, err))
	}
	result := []mcp.Content{&mcp.TextContent{Text: outcome}}
	return &mcp.CallToolResult{Content: append(result, content...)}
}
