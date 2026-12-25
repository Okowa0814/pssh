package main

import (
    "errors"
    "fmt"
    "os"
    "os/exec"
    "os/signal"
    "syscall"

    "github.com/charmbracelet/x/term"
)

// connectionFailed is the exit code ssh uses for its own errors. A connection
// that drops later ends with it too; ssh offers no way to tell the two apart.
const connectionFailed = 255

const ctrlC = 3

// connect runs ssh in this terminal until it ends.
func connect(sshPath string, args []string) (*os.ProcessState, error) {
    // Ctrl+C reaches this process as well as ssh, and must only end ssh. Catch
    // it instead of ignoring it, because ssh would inherit an ignored signal.
    signals := make(chan os.Signal, 1)
    signal.Notify(signals, syscall.SIGINT, syscall.SIGQUIT)
    defer signal.Stop(signals)

    cmd := exec.Command(sshPath, args...)
    cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
    err := cmd.Run()
    var exit *exec.ExitError
    if err != nil && !errors.As(err, &exit) {
        return nil, err
    }
    return cmd.ProcessState, nil
}

// exitCode follows the shell: 128 + signal number for a killed process.
func exitCode(state *os.ProcessState) int {
    if status, ok := state.Sys().(syscall.WaitStatus); ok && status.Signaled() {
        return 128 + int(status.Signal())
    }
    return state.ExitCode()
}

// cancelled reports whether Ctrl+C ended ssh. That happens only while it
// connects: in a session, Ctrl+C goes to the remote side.
func cancelled(state *os.ProcessState) bool {
    status, ok := state.Sys().(syscall.WaitStatus)
    return ok && status.Signaled() && status.Signal() == syscall.SIGINT
}

// waitForKey keeps the ssh error on screen until a key is pressed. It returns
// false if the user wants to leave, or if there is no terminal to read from.
func waitForKey(alias string) bool {
    fd := os.Stdin.Fd()
    state, err := term.MakeRaw(fd)
    if err != nil {
        return false
    }
    defer fmt.Println()
    defer term.Restore(fd, state)

    fmt.Printf("\r\n%s 連線失敗或中斷。按任意鍵回到面板，Ctrl+C 離開。", printable(alias))
    key := make([]byte, 64) // one read takes a whole escape sequence
    n, err := os.Stdin.Read(key)
    return err == nil && n > 0 && key[0] != ctrlC
}
