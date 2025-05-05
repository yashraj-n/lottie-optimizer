package main

import (
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/alecthomas/kong"
	"github.com/charmbracelet/log"
	"github.com/schollz/progressbar/v3"

	"github.com/yashraj-n/lottie-optimizer/internal/optimizer"
	"github.com/yashraj-n/lottie-optimizer/internal/utils"
	"github.com/yashraj-n/lottie-optimizer/types"
)

var cli struct {
	Optimize struct {
		Path   string       `arg:"" help:"Path to the lottie file or directory."`
		Config types.Config `embed:""`
	} `cmd:"" help:"Optimize Lottie JSON files."`
}

func main() {
	ctx := kong.Parse(&cli,
		kong.UsageOnError(),
		kong.Name("lottie-optimizer"),
		kong.Description("⚡ Fast and minimal Lottie JSON optimizer for web and mobile"),
	)
	if cli.Optimize.Config.Verbose {
		log.SetLevel(log.DebugLevel)
	}

	switch ctx.Command() {
	case "optimize <path>":
		optimizeCmd()
	default:
		log.Fatalf("Unknown command: %s", ctx.Command())
	}
}

func optimizeCmd() {
	src := cli.Optimize.Path
	cfg := &cli.Optimize.Config

	files, err := utils.LottieFiles(src)
	if err != nil {
		log.Fatalf("discovering lottie files: %v", err)
	}
	log.Infof("Total Lottie files: %d", len(files))
	if len(files) == 0 {
		log.Warn("nothing to do")
		return
	}

	utils.MustPrepareOutput(cfg.Output, utils.IsDir(src))

	bar := progressbar.Default(int64(len(files)))
	var done int64

	sem := make(chan struct{}, runtime.NumCPU())
	var wg sync.WaitGroup
	for _, f := range files {
		sem <- struct{}{}
		wg.Add(1)
		go func(path string) {
			defer func() { <-sem; wg.Done() }()

			outName, outDir := utils.ResolveOutput(path, cfg.Output, utils.IsDir(src))
			optimized, err := optimizer.Optimize(path, cfg)
			if err != nil {
				log.Errorf("optimize %s: %v", path, err)
				return
			}
			if err := utils.WriteFile(outDir, outName, optimized.Data); err != nil {
				log.Errorf("write file: %v", err)
				return
			}

			if len(files) == 1 {
				log.Infof("File saved to: %s", filepath.Join(outDir, outName))
			} else {
				log.Infof("File saved to: %s", outName)
			}

			atomic.AddInt64(&done, 1)
			_ = bar.Add(1)
		}(f)
	}
	wg.Wait()
	log.Infof("Optimized %d / %d files", done, len(files))
}
