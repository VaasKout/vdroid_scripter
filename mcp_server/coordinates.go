package main

import "fmt"

const pointFormat = "%d:%d"

func screenCoord(frame int) int {
	return frame / screenShrink
}

func frameCoord(screen int) int {
	return screen * screenShrink
}

func parsePoint(value string) (int, int, error) {
	var x, y int
	_, err := fmt.Sscanf(value, pointFormat, &x, &y)
	if err != nil {
		return 0, 0, fmt.Errorf("point %q is not x:y in capture pixels", value)
	}
	return x, y, nil
}

func framePoint(value string) (string, error) {
	x, y, err := parsePoint(value)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(pointFormat, frameCoord(x), frameCoord(y)), nil
}

func screenPoint(value string) string {
	x, y, err := parsePoint(value)
	if err != nil {
		return value
	}
	return fmt.Sprintf(pointFormat, screenCoord(x), screenCoord(y))
}

func frameLandmarks(landmarks []landmarkInput) ([]landmarkInput, error) {
	if len(landmarks) == 0 {
		return landmarks, nil
	}
	framed := make([]landmarkInput, len(landmarks))
	for index, landmark := range landmarks {
		framed[index] = landmark
		if landmark.Type != pointLandmark {
			continue
		}
		value, err := framePoint(landmark.Value)
		if err != nil {
			return nil, err
		}
		framed[index].Value = value
	}
	return framed, nil
}

func frameSteps(steps []stepInput) ([]stepInput, error) {
	framed := make([]stepInput, len(steps))
	for index, step := range steps {
		framed[index] = step
		if step.Event == typeTextEvent {
			continue
		}
		landmarks, err := frameLandmarks(step.Landmarks)
		if err != nil {
			return nil, fmt.Errorf("step %d: %w", index+1, err)
		}
		framed[index].Landmarks = landmarks
	}
	return framed, nil
}
