package ffmpeg

import (
	"fmt"
	"log/slog"
	"os"

	errs "github.com/slugger7/exorcist/apps/server/internal/errors"
	ffmpeg_go "github.com/u2takey/ffmpeg-go"
)

type ConvertDto struct {
	InputFilePath      string
	OutputFilePath     string
	Dimension          Dimension
	ConstantRateFactor *int
	VariableBitrate    *int
	ForcePixelFormat   *string
}

func Convert(c ConvertDto) error {
	if *c.Dimension.Height <= 0 {
		return fmt.Errorf(ErrNegativeHeight, *c.Dimension.Height)
	}
	if *c.Dimension.Width <= 0 {
		return fmt.Errorf(ErrNegativeWidth, *c.Dimension.Width)
	}

	ouptutArgs := ffmpeg_go.KwArgs{
		"vaapi_device": "/dev/dri/renderD128",
		"vf":           fmt.Sprintf("format=nv12,hwupload,scale_vaapi=%v:%v'", *c.Dimension.Width, *c.Dimension.Height),
		"c:v":          "h264_vaapi",
		"c:a":          "copy",
	}

	if c.ConstantRateFactor != nil {
		ouptutArgs["crf"] = *c.ConstantRateFactor
	}

	if c.ForcePixelFormat != nil && *c.ForcePixelFormat != "" {
		ouptutArgs["pix_fmt"] = *c.ForcePixelFormat
	}

	ffmpegCmd := ffmpeg_go.Input(c.InputFilePath, ffmpeg_go.KwArgs{"hwaccel": "vaapi"}).
		Output(c.OutputFilePath, ouptutArgs)
	slog.Info("ffmpegCmd", slog.String("cmd", ffmpegCmd.String()))
	err := ffmpegCmd.Run()
	if err != nil {
		str := err.Error()
		_ = str
		_ = os.Remove(c.OutputFilePath)
		return errs.BuildError(err, "error converting %v to %v", c.InputFilePath, c.OutputFilePath)
	}

	return nil
}
