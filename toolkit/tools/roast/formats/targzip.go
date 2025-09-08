// Copyright (c) Microsoft Corporation.
// Licensed under the MIT License.

package formats

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/microsoft/azurelinux/toolkit/tools/internal/shell"
	"github.com/microsoft/azurelinux/toolkit/tools/internal/systemdependency"
)

// TarGzipType represents the tar.gz format
const TarGzipType = "tar.gz"

// TarGzip implements Converter interface to convert a RAW image into a tar.gz file
type TarGzip struct {
}

// Convert converts the image in the tar.gz format
func (t *TarGzip) Convert(input, output string, isInputFile bool) (err error) {
	const squashErrors = false

	tool, err := systemdependency.GzipTool()
	if err != nil {
		return
	}

	sourceDateEpoch := os.Getenv("SOURCE_DATE_EPOCH")
	if sourceDateEpoch == "" {
		println("SOURCE_DATE_EPOCH not set, using current time")
		sourceDateEpoch = fmt.Sprintf("%d", time.Now().Unix())
	}

	tarFlags := "--sort=name --format=posix " +
		"--pax-option=exthdr.name=%d/PaxHeaders/%f " +
		"--pax-option=delete=atime,delete=ctime " +
		"--clamp-mtime --mtime=@" + sourceDateEpoch + " " +
		"--numeric-owner --owner=0 --group=0 " +
		"--mode=go+u,go-w"

	println("Using set TAR_FLAGS:", tarFlags)
	tarFlagArgs := strings.Fields(tarFlags)
	if isInputFile {
		args := append([]string{"--xattrs", "--selinux"}, tarFlagArgs...)
		args = append(args, "-I", tool, "-cf", output, input)
		err = shell.ExecuteLive(squashErrors, "tar", args...)
	} else {
		args := append([]string{"--xattrs", "--selinux"}, tarFlagArgs...)
		args = append(args, "-I", tool, "-cf", output, "-C", input, ".")
		err = shell.ExecuteLive(squashErrors, "tar", args...)
	}

	return
}

// Extension returns the filetype extension produced by this converter.
func (t *TarGzip) Extension() string {
	return TarGzipType
}

// NewTarGzip returns a new TarGzip format encoder
func NewTarGzip() *TarGzip {
	return &TarGzip{}
}
