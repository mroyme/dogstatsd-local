package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"time"

	"charm.land/lipgloss/v2"
	"charm.land/log/v2"
	catppuccin "github.com/catppuccin/go"
	"github.com/charmbracelet/colorprofile"
	"github.com/mroyme/dogstatsd-local/v2/internal/format"
	"github.com/mroyme/dogstatsd-local/v2/internal/format/json"
	"github.com/mroyme/dogstatsd-local/v2/internal/format/pretty"
	"github.com/mroyme/dogstatsd-local/v2/internal/format/raw"
	"github.com/mroyme/dogstatsd-local/v2/internal/format/short"
	"github.com/mroyme/dogstatsd-local/v2/internal/forwarder"
	"github.com/mroyme/dogstatsd-local/v2/internal/messages"
	"github.com/mroyme/dogstatsd-local/v2/internal/server"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
	builtBy = "unknown"
)

func main() {
	host := flag.String("host", "0.0.0.0", "Bind address")
	port := flag.Int("port", 8125, "Listen port")
	out := flag.String("out", "pretty", "Output format: json|pretty|raw|short")
	forward := flag.String("forward", "", "Forward raw datagrams to an upstream DogStatsD server (e.g. 127.0.0.1:8126)")
	maxNameWidth := flag.Int("max-name-width", 50,
		"Maximum length of name. Only used for 'pretty' format, increase if name is truncated."+
			" Values below 50 have no effect.")
	maxValueWidth := flag.Int("max-value-width", 15,
		"Maximum length of value. Only used for 'pretty' format, increase if value is truncated")
	debug := flag.Bool("debug", false, "Enable debug mode")
	showVersion := flag.Bool("version", false, "Print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("dogstatsd-local %s (commit=%s date=%s builtBy=%s)\n", version, commit, date, builtBy)
		os.Exit(0)
	}

	logger := getLogger(*debug)

	var formatHandler format.Handler
	switch *out {
	case "json":
		logger.SetFormatter(log.JSONFormatter)
		formatHandler = &json.Handler{Logger: logger}
	case "short":
		formatHandler = &short.Handler{Logger: logger}
	case "raw":
		formatHandler = &raw.Handler{Logger: logger}
	default:
		theme := catppuccin.Mocha
		if lipgloss.Writer.Profile > colorprofile.ASCII && !lipgloss.HasDarkBackground(os.Stdin, os.Stdout) {
			theme = catppuccin.Latte
		}
		formatHandler = &pretty.Handler{
			Logger:     logger,
			Theme:      theme,
			NameWidth:  *maxNameWidth,
			ValueWidth: *maxValueWidth,
		}
	}

	asyncMessageHandler := messages.Handler{
		Logger:     logger,
		Out:        formatHandler.New(),
		PoolSize:   1000,
		BufferSize: 10000,
	}
	messageHandler := asyncMessageHandler.New()

	var forwardFunc func([]byte)
	var fwd *forwarder.Forwarder
	if *forward != "" {
		fwd = &forwarder.Forwarder{
			Logger:  logger,
			Address: *forward,
		}
		if err := fwd.Start(); err != nil {
			logger.Fatal("failed to start forwarder", "addr", *forward, "err", err)
		}
		logger.Infof("forwarding datagrams to %s", *forward)
		forwardFunc = fwd.Forward
	}

	var wg sync.WaitGroup

	addr := fmt.Sprintf("%s:%d", *host, *port)
	logger.Infof("listening over UDP at %s", addr)
	srv := server.NewServer(addr, messageHandler.Handle, forwardFunc, logger)
	wg.Add(1)
	go func(srv server.Server) {
		defer wg.Done()
		if err := srv.Listen(); err != nil {
			logger.Fatal(err)
		}
	}(srv)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	<-sigCh

	if err := srv.Stop(); err != nil {
		logger.Error(err)
	}
	if fwd != nil {
		if err := fwd.Stop(); err != nil {
			logger.Error(err)
		}
	}
	wg.Wait()
	messageHandler.Stop()
}

func getLogger(debug bool) *log.Logger {
	var logLevel log.Level
	var logReportCaller bool
	logTimeFormat := time.TimeOnly
	if debug {
		logLevel = log.DebugLevel
		logReportCaller = true
		logTimeFormat = time.RFC3339
	}

	logger := log.NewWithOptions(os.Stderr, log.Options{
		Level:           logLevel,
		ReportCaller:    logReportCaller,
		ReportTimestamp: true,
		TimeFormat:      logTimeFormat,
	})
	// Keep the original four-character level labels in text output.
	styles := log.DefaultStyles()
	for level, style := range styles.Levels {
		styles.Levels[level] = style.UnsetWidth().MaxWidth(4)
	}
	logger.SetStyles(styles)
	return logger
}
