// Command scadabench_portable is ScadaBench-Portable-<version>.exe (ADR-0083, ADR-0063): one
// exe that runs ScadaBench directly. It holds the exact installed ScadaBench folder, copies it
// once to ScadaBench-data/app/<content hash> beside itself and runs that ScadaBench.exe, so
// the workers keep one stable path per build (Windows firewall rules name the program path).
// The project, settings and logs are in the same data folder as every other ScadaBench,
// %LOCALAPPDATA%\ScadaBench\data (ADR-0157), so each copy opens the last project the user
// had open; the engine adopts the project an older portable kept in ScadaBench-data once.
// Without LOCALAPPDATA, ScadaBench-data stays the data folder.
package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"studio-engine/internal/desktop"
	"studio-engine/internal/store/datafolder"
)

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	desktop.AttachParentTerminal()
	executable, err := os.Executable()
	if err != nil {
		return fail(err)
	}
	beside := filepath.Join(filepath.Dir(executable), dataFolder)
	folder, err := stage(payload, beside)
	if err != nil {
		return fail(err)
	}
	data := datafolder.Default()
	if data == "" {
		data = beside
	}
	arguments := engineArguments(args, data)
	command := exec.Command(filepath.Join(folder, "ScadaBench.exe"), arguments...)
	command.Dir = folder
	if len(arguments) > len(args) && data != beside { // the data folder is ours to choose
		command.Env = append(os.Environ(), datafolder.AdoptEnv+"="+beside)
	}
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := command.Start(); err != nil {
		return fail(err)
	}
	// This exe was started by the user; hand the foreground right to ScadaBench, which may
	// have to bring an already running window to the front.
	desktop.AllowForeground(command.Process.Pid)
	err = command.Wait()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode()
	}
	if err != nil {
		return fail(err)
	}
	return 0
}

// engineArguments passes the user's arguments and adds --data-dir <data> unless they name a
// data folder or start a helper mode that takes no options.
func engineArguments(args []string, data string) []string {
	if len(args) > 0 && (args[0] == "--network-helper" || args[0] == "--fold-journal") {
		return args
	}
	for _, argument := range args {
		if argument == "--data-dir" || strings.HasPrefix(argument, "--data-dir=") {
			return args
		}
	}
	return append([]string{"--data-dir", data}, args...)
}

func fail(err error) int {
	desktop.TellUser("ScadaBench could not start: "+err.Error(), true)
	return 1
}
