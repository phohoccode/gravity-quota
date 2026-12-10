package profiles

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var exportName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,100}\.(csv|json)$`)

// ExportFile confines output to the private exports directory. Credential/profile
// files and arbitrary external paths can never be overwritten through this API.
func (s Store) ExportFile(ctx context.Context, name string, overwrite bool, write func(io.Writer) error) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := checkACL(s.Root, true, true); err != nil {
		return "", err
	}
	directory := filepath.Join(s.Root, "exports")
	if err := checkACL(directory, true, true); errors.Is(err, os.ErrNotExist) {
		if err := createPrivateDir(directory); err != nil && !errors.Is(err, os.ErrExist) {
			return "", err
		}
	} else if err != nil {
		return "", err
	}
	if err := checkACL(directory, true, true); err != nil {
		return "", err
	}
	if filepath.IsAbs(name) {
		clean := filepath.Clean(name)
		if !strings.EqualFold(filepath.Dir(clean), directory) {
			return "", errors.New("exports must stay inside the private application exports directory")
		}
		name = filepath.Base(clean)
	}
	if !exportName.MatchString(name) || name != filepath.Base(name) {
		return "", errors.New("use a simple .csv or .json filename inside the private exports directory")
	}
	stem := strings.ToUpper(strings.Split(name, ".")[0])
	if stem == "CON" || stem == "PRN" || stem == "AUX" || stem == "NUL" || (len(stem) == 4 && (strings.HasPrefix(stem, "COM") || strings.HasPrefix(stem, "LPT")) && stem[3] >= '1' && stem[3] <= '9') {
		return "", errors.New("reserved Windows export filename")
	}
	destination := filepath.Join(directory, name)
	if err := checkACL(destination, false, false); err == nil {
		if !overwrite {
			return "", fmt.Errorf("export exists; confirm overwrite explicitly")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	temp, err := os.CreateTemp(directory, ".history-export-")
	if err != nil {
		return "", err
	}
	defer os.Remove(temp.Name())
	if err := checkACL(temp.Name(), false, false); err != nil {
		_ = temp.Close()
		return "", err
	}
	writeErr := write(temp)
	if writeErr == nil {
		writeErr = ctx.Err()
	}
	if writeErr == nil {
		writeErr = temp.Sync()
	}
	closeErr := temp.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return "", err
	}
	if err := checkACL(directory, true, true); err != nil {
		return "", err
	}
	if err := movePrivatePath(temp.Name(), destination, overwrite); err != nil {
		return "", err
	}
	return destination, nil
}
