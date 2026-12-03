package main

import (
	"context"
	"fmt"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type landmarkInput struct {
	Type   string `json:"type" jsonschema:"image | text | yolo | point"`
	Value  string `json:"value" jsonschema:"image name, text, yolo class or point as x:y in capture pixels; for type_text the text to type"`
	Locale string `json:"locale,omitempty" jsonschema:"Tesseract code of value, default eng"`
}

type stepInput struct {
	Event     string          `json:"event,omitempty" jsonschema:"tap, long_tap, type_text, swipe_up/down/left/right (a fling) or the same with _small, _medium or _big for a sized swipe that comes to rest (swipe_up_big), a library action, or empty = visibility check"`
	Landmarks []landmarkInput `json:"landmarks,omitempty" jsonschema:"target chain, event on the last; empty = replay verbatim"`
	Timeout   *int            `json:"timeout,omitempty" jsonschema:"ms"`
	Delay     *int            `json:"delay,omitempty" jsonschema:"ms"`
}

type queueStepsInput struct {
	Serial string      `json:"serial,omitempty" jsonschema:"device serial"`
	Steps  []stepInput `json:"steps" jsonschema:"in execution order"`
	Look   string      `json:"look,omitempty" jsonschema:"scan or capture: also return the screen the batch ended on"`
}

func (s *Server) handleQueueSteps(
	ctx context.Context,
	req *mcp.CallToolRequest,
	in queueStepsInput,
) (*mcp.CallToolResult, any, error) {
	if len(in.Steps) == 0 {
		return nil, nil, fmt.Errorf("steps are required")
	}
	err := s.features.validLook(in.Look)
	if err != nil {
		return nil, nil, err
	}
	for index, step := range in.Steps {
		if step.Event == "" && len(step.Landmarks) == 0 {
			return nil, nil, fmt.Errorf("every step needs an event or a target")
		}
		if misplacedPoint(step) {
			return nil, nil, fmt.Errorf(
				"step %d: a point is the only landmark of a tap or long_tap, no other step takes one",
				index+1,
			)
		}
	}

	serial, err := s.resolveSerial(in.Serial)
	if err != nil {
		return nil, nil, err
	}
	steps, err := frameSteps(in.Steps)
	if err != nil {
		return nil, nil, err
	}
	err = s.api.queueSteps(serial, steps)
	if err != nil {
		return nil, nil, err
	}

	status, finished, err := s.waitUntilNotRunning(ctx, serial, toolWaitSec*time.Second)
	if err != nil {
		return nil, nil, err
	}
	prefix := fmt.Sprintf("queued %d steps", len(in.Steps))
	outcome := batchOutcome(prefix, status, finished)
	run := batchRun{status: status, finished: finished}
	chains := stepChains(in.Steps)
	look := lookFor(serial, in.Look, chains)
	return s.batchResult(ctx, outcome, run, look), nil, nil
}

func misplacedPoint(step stepInput) bool {
	if step.Event == typeTextEvent {
		return false
	}
	tapping := step.Event == tapEvent || step.Event == longTapEvent
	if tapping && len(step.Landmarks) == 1 {
		return false
	}
	for _, landmark := range step.Landmarks {
		if landmark.Type == pointLandmark {
			return true
		}
	}
	return false
}
