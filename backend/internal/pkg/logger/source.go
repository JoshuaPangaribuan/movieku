package logger

import (
	"path"
	"runtime"
	"strconv"
	"strings"
)

const unknownSource = "unknown"

func sourceOf(origin uintptr) string {
	if origin == 0 {
		return unknownSource
	}
	frame, _ := runtime.CallersFrames([]uintptr{origin}).Next()
	if frame.File == "" {
		return unknownSource
	}
	return shortPath(frame.File) + ":" + strconv.Itoa(frame.Line)
}

func shortPath(file string) string {
	const internalFolder = "/internal/"
	_, after, ok := strings.CutLast(file, internalFolder)
	if !ok {
		return path.Base(file)
	}
	inside := after

	if insideModules, ok := strings.CutPrefix(inside, "modules/"); ok {
		_, insideModule, _ := strings.Cut(insideModules, "/")
		return insideModule
	}
	return strings.TrimPrefix(inside, "pkg/")
}
