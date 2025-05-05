package types

type Config struct {
	Quality               int    `kong:"help='Quality of the output image',default=75,short='q'"`
	WidthReductionFactor  int    `kong:"help='Width reduction factor, divide the width by this factor',default=2,short='w'"`
	HeightReductionFactor int    `kong:"help='Height reduction factor, divide the height by this factor',default=2,short='h'"`
	Output                string `short:"o" help:"Output path" default:"./optimized.json"`
	Verbose               bool   `kong:"help='Verbose output',short='v',default=false"`
	Lossless              bool   `kong:"help='Lossless output',short='l',default=false"`
}

type OptimizedFile struct {
	Name string
	Data []byte
}
