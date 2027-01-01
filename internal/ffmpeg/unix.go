//go:build !windows

package ffmpeg

import "os/exec"

func configure(*exec.Cmd) {}
