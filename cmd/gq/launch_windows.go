package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/inconshreveable/mousetrap"
	"github.com/spf13/cobra"
	"golang.org/x/sys/windows"
)

func prepareLaunch() (bool, error) {
	// The executable uses the console subsystem and supports opening from Explorer.
	// Cobra's default pre-execution hook treats this launch as an error.
	cobra.MousetrapHelpText = ""
	if len(os.Args) != 1 || !mousetrap.StartedByExplorer() {
		return false, nil
	}
	if consoleFile(os.Stdin) && consoleFile(os.Stdout) && consoleFile(os.Stderr) {
		return true, nil
	}

	// Windows normally provides the configured default terminal on launch.
	// If the process was started detached, allocate one in this process.
	if _, err := windows.GetConsoleCP(); err != nil {
		allocate := windows.NewLazySystemDLL("kernel32.dll").NewProc("AllocConsole")
		if ok, _, err := allocate.Call(); ok == 0 {
			return false, fmt.Errorf("could not open a Windows console: %w", err)
		}
	}
	for _, stream := range []struct {
		file   **os.File
		handle uint32
		device string
		mode   int
	}{
		{&os.Stdin, windows.STD_INPUT_HANDLE, "CONIN$", os.O_RDONLY},
		{&os.Stdout, windows.STD_OUTPUT_HANDLE, "CONOUT$", os.O_WRONLY},
		{&os.Stderr, windows.STD_ERROR_HANDLE, "CONOUT$", os.O_WRONLY},
	} {
		if consoleFile(*stream.file) {
			continue
		}
		file, err := os.OpenFile(stream.device, stream.mode, 0)
		if err != nil {
			return true, fmt.Errorf("could not open console device %s: %w", stream.device, err)
		}
		if err := windows.SetStdHandle(stream.handle, windows.Handle(file.Fd())); err != nil {
			file.Close()
			return true, fmt.Errorf("could not connect console device %s: %w", stream.device, err)
		}
		*stream.file = file
	}
	return true, nil
}

func consoleFile(file *os.File) bool {
	var mode uint32
	return file != nil && windows.GetConsoleMode(windows.Handle(file.Fd()), &mode) == nil
}

func waitForClose() {
	if consoleFile(os.Stdin) {
		fmt.Fprintln(os.Stderr, "Press Enter to close GravityQuota.")
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
	}
}
