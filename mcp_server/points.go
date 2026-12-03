package main

import (
	"fmt"
	"strconv"
	"strings"
)

const pointSeparator = ":"

func frameCoord(value int) int {
	return value * screenShrink
}

func screenCoord(value int) int {
	return (value + screenShrink/2) / screenShrink
}

func parsePoint(value string) (int, int, bool) {
	left, right, found := strings.Cut(value, pointSeparator)
	if !found {
		return 0, 0, false
	}
	x, errX := strconv.Atoi(strings.TrimSpace(left))
	y, errY := strconv.Atoi(strings.TrimSpace(right))
	if errX != nil || errY != nil {
		return 0, 0, false
	}
	return x, y, true
}

func formatPoint(x int, y int) string {
	return strconv.Itoa(x) + pointSeparator + strconv.Itoa(y)
}

func screenPoint(value string) string {
	x, y, ok := parsePoint(value)
	if !ok {
		return value
	}
	return formatPoint(screenCoord(x), screenCoord(y))
}

func frameLandmarks(landmarks []landmarkInput) ([]landmarkInput, error) {
	converted := make([]landmarkInput, 0, len(landmarks))
	for _, landmark := range landmarks {
		if landmark.Type != pointLandmark {
			converted = append(converted, landmark)
			continue
		}
		x, y, ok := parsePoint(landmark.Value)
		if !ok {
			return nil, fmt.Errorf("a point is written x:y, got %q", landmark.Value)
		}
		landmark.Value = formatPoint(frameCoord(x), frameCoord(y))
		converted = append(converted, landmark)
	}
	return converted, nil
}

func frameSteps(steps []stepInput) ([]stepInput, error) {
	converted := make([]stepInput, 0, len(steps))
	for index, step := range steps {
		landmarks, err := frameLandmarks(step.Landmarks)
		if err != nil {
			return nil, fmt.Errorf("step %d: %w", index+1, err)
		}
		step.Landmarks = landmarks
		converted = append(converted, step)
	}
	return converted, nil
}
