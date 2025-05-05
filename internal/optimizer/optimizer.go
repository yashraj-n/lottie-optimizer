package optimizer

import (
	"encoding/json"
	"os"

	"github.com/charmbracelet/log"
	"github.com/h2non/bimg"

	"github.com/yashraj-n/lottie-optimizer/internal/utils"
	"github.com/yashraj-n/lottie-optimizer/types"
)

func readLottieJSON(path string) (types.Animation, error) {
	var anim types.Animation
	b, err := os.ReadFile(path)
	if err != nil {
		return anim, err
	}
	if err := json.Unmarshal(b, &anim); err != nil {
		return anim, err
	}
	return anim, nil
}

func Optimize(path string, cfg *types.Config) (types.OptimizedFile, error) {
	lottie, err := readLottieJSON(path)
	if err != nil {
		return types.OptimizedFile{}, err
	}

	newW := (lottie.W + cfg.WidthReductionFactor - 1) / cfg.WidthReductionFactor
	newH := (lottie.H + cfg.HeightReductionFactor - 1) / cfg.HeightReductionFactor
	log.Debugf("%s original %dx%d → %dx%d", lottie.Nm, lottie.W, lottie.H, newW, newH)

	lottie.W, lottie.H = newW, newH
	newAssets := make([]types.Asset, 0, len(lottie.Assets))
	for _, a := range lottie.Assets {
		opt, err := optimizeAsset(a, cfg)
		if err != nil {
			log.Errorf("asset: %v", err)
			continue
		}
		newAssets = append(newAssets, opt)
	}
	lottie.Assets = newAssets

	data, err := json.Marshal(lottie)
	if err != nil {
		return types.OptimizedFile{}, err
	}
	return types.OptimizedFile{Name: lottie.Nm, Data: data}, nil
}

func optimizeAsset(a types.Asset, cfg *types.Config) (types.Asset, error) {
	if a.P == "" {
		return a, nil
	}
	raw, err := utils.DecodeBase64URL(a.P)
	if err != nil {
		return types.Asset{}, err
	}

	h := (a.H + cfg.HeightReductionFactor - 1) / cfg.HeightReductionFactor
	w := (a.W + cfg.WidthReductionFactor - 1) / cfg.WidthReductionFactor

	optBytes, err := bimg.NewImage(raw).Process(bimg.Options{
		Type:     bimg.WEBP,
		Quality:  cfg.Quality,
		Height:   h,
		Width:    w,
		Lossless: cfg.Lossless,
	})
	if err != nil {
		return types.Asset{}, err
	}

	a.H, a.W = h, w
	a.P = utils.ImageToBase64URL(optBytes, "webp")
	return a, nil
}
