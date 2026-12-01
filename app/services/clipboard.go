package services

import (
	"context"
	"log/slog"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.design/x/clipboard"
)

func init() {
	err := clipboard.Init()
	if err != nil {
		panic(err)
	}
}

type Clipboard struct{}

func ClipboardService() application.Service {
	return application.NewServiceWithOptions(&Clipboard{}, application.ServiceOptions{Route: "/clipboard"})
}

func (c *Clipboard) Write(text string) {
	if _, err := clipboard.Write(context.Background(), clipboard.FmtText, unsafe.Slice(unsafe.StringData(text), len(text))); err != nil {
		slog.Error("write clipboard", "err", err)
	}
}

func (c *Clipboard) Read() string {
	data, err := clipboard.Read(context.Background(), clipboard.FmtText)
	if err != nil {
		slog.Error("read clipboard", "err", err)
		return ""
	}
	return unsafe.String(unsafe.SliceData(data), len(data))
}
