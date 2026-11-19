package logger

import (
	"io"
	"log/slog"
	"path"
	"strconv"
	"strings"
)

const (
	KeyCaller       = "caller"
	KeyErr          = "err"
	KeyAddr         = "addr"
	KeyRequestID    = "request_id"
	KeyMethod       = "method"
	KeyPath         = "path"
	KeyStatus       = "status"
	KeyDuration     = "duration"
	KeyPanic        = "panic"
	KeyStack        = "stack"
	KeyProductID    = "product_id"
	KeyStorage      = "storage"
	typeParamsStart = "["
	pathSeparator   = "/"
	symbolSeparator = "."
)

func New(w io.Writer) *slog.Logger {
	return slog.New(contextHandler{Handler: slog.NewJSONHandler(w, &slog.HandlerOptions{
		AddSource:   true,
		ReplaceAttr: replaceSource,
	})})
}

func replaceSource(groups []string, attr slog.Attr) slog.Attr {
	if len(groups) > 0 || attr.Key != slog.SourceKey {
		return attr
	}

	source, ok := attr.Value.Any().(*slog.Source)
	if !ok {
		return attr
	}

	return slog.String(KeyCaller, caller(source))
}

func caller(source *slog.Source) string {
	return packagePath(source.Function) + pathSeparator + path.Base(source.File) + ":" + strconv.Itoa(source.Line)
}

func packagePath(function string) string {
	function, _, _ = strings.Cut(function, typeParamsStart)

	start := strings.LastIndex(function, pathSeparator) + 1
	end := strings.Index(function[start:], symbolSeparator)

	if end < 0 {
		return function
	}

	return function[:start+end]
}
