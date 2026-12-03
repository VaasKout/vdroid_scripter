package main

import (
	"os"
	"strconv"
)

const (
	scanEnv        = "VDROID_SCAN"
	routeSavingEnv = "VDROID_ROUTE_SAVING"
)

type features struct {
	Scan        bool
	RouteSaving bool
}

func featuresFromEnv() features {
	scan := envEnabled(scanEnv)
	routeSaving := envEnabled(routeSavingEnv)
	return features{Scan: scan, RouteSaving: routeSaving}
}

func envEnabled(name string) bool {
	value := os.Getenv(name)
	enabled, err := strconv.ParseBool(value)
	if err != nil {
		return false
	}
	return enabled
}
