//go:build !windows

package profiles

import (
	"context"
	"errors"
	"os"
)

var errWindows = errors.New("managed profiles require Windows and a private NTFS directory")

func checkLocalDrive(string) error                     { return errWindows }
func defaultRoot() string                              { return "" }
func createPrivateDir(string) error                    { return errWindows }
func normalPath(string, bool) error                    { return errWindows }
func checkACL(string, bool, bool) error                { return errWindows }
func sessionStamp(string) (string, error)              { return "", errWindows }
func lockFile(context.Context, string) (func(), error) { return nil, errWindows }
func movePrivatePath(string, string, bool) error       { return errWindows }
func openPrivateRead(string) (*os.File, error)         { return nil, errWindows }
