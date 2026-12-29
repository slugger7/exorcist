package ffmpeg

import (
	"fmt"
	"log/slog"
	"os"

	errs "github.com/slugger7/exorcist/apps/server/internal/errors"
	ffmpeg_go "github.com/u2takey/ffmpeg-go"
)

type VideoEncoding string

const (
	VideoEncoding_h264 VideoEncoding = "h264_vaapi"
	VideoEncoding_hevc VideoEncoding = "hevc_vaapi"
	VideoEncoding_av1  VideoEncoding = "av1_vaapi"
)

var VideoEncodingAllValues = []VideoEncoding{
	VideoEncoding_h264,
	VideoEncoding_hevc,
	VideoEncoding_av1,
}

func (v VideoEncoding) String() string {
	return string(v)
}

type ConvertDto struct {
	HardwareAcceleratedDecode bool
	InputFilePath             string
	OutputFilePath            string
	Dimension                 Dimension
	ConstantRateFactor        *int
	VariableBitrate           *int
	ForcePixelFormat          *string
	VideoEncoding             *VideoEncoding
}

func Convert(c ConvertDto) error {
	if *c.Dimension.Height <= 0 {
		return fmt.Errorf(ErrNegativeHeight, *c.Dimension.Height)
	}
	if *c.Dimension.Width <= 0 {
		return fmt.Errorf(ErrNegativeWidth, *c.Dimension.Width)
	}

	if c.VideoEncoding == nil || string(*c.VideoEncoding) == "" {
		*c.VideoEncoding = VideoEncoding_h264
	}

	ouptutArgs := ffmpeg_go.KwArgs{
		"vaapi_device": "/dev/dri/renderD128",
		"vf":           fmt.Sprintf("format=nv12,hwupload,scale_vaapi=%v:%v'", *c.Dimension.Width, *c.Dimension.Height),
		"c:v":          *c.VideoEncoding,
	}

	if c.ConstantRateFactor != nil {
		ouptutArgs["crf"] = *c.ConstantRateFactor
	}

	if c.ForcePixelFormat != nil && *c.ForcePixelFormat != "" {
		ouptutArgs["pix_fmt"] = *c.ForcePixelFormat
	}

	inputArgs := ffmpeg_go.KwArgs{}
	if c.HardwareAcceleratedDecode {
		inputArgs = ffmpeg_go.KwArgs{"hwaccel": "vaapi", "hwaccel_device": "/dev/dri/renderD128"}
	}

	ffmpegCmd := ffmpeg_go.Input(c.InputFilePath, inputArgs).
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
