package main

import (
    "bytes"
    "context"
    "errors"
    "os"
    "os/exec"
    "strings"
    "time"
)

const resolveTimeout = 5 * time.Second

type field struct {
    name  string
    value string
}

// shownFields lists the settings to display, by their name in "ssh -G" output.
var shownFields = []struct{ key, name string }{
    {"hostname", "HostName"},
    {"user", "User"},
    {"port", "Port"},
    {"identityfile", "IdentityFile"},
    {"proxyjump", "ProxyJump"},
    {"localforward", "LocalForward"},
    {"remoteforward", "RemoteForward"},
}

// sshArgs builds ssh arguments for alias. "--" keeps the alias from being read
// as an option.
func sshArgs(alias string, options ...string) []string {
    return append(options, "--", alias)
}

// resolveHost asks OpenSSH for the settings that apply to alias, so that
// "Host *" and Match blocks count exactly as they do on a real connection.
func resolveHost(sshPath, alias, home string) ([]field, error) {
    ctx, cancel := context.WithTimeout(context.Background(), resolveTimeout)
    defer cancel()

    var stderr bytes.Buffer
    cmd := exec.CommandContext(ctx, sshPath, sshArgs(alias, "-G")...)
    cmd.Stderr = &stderr
    cmd.WaitDelay = time.Second // a "Match exec" child may keep the pipe open
    output, err := cmd.Output()
    if ctx.Err() != nil {
        return nil, errors.New("ssh -G 逾時")
    }
    if err != nil {
        if text := strings.TrimSpace(stderr.String()); text != "" {
            return nil, errors.New(text)
        }
        return nil, err
    }
    return parseResolved(string(output), home, fileExists), nil
}

func parseResolved(output, home string, exists func(string) bool) []field {
    values := map[string][]string{}
    for line := range strings.Lines(output) {
        key, value, ok := strings.Cut(strings.TrimSpace(line), " ")
        if !ok || value == "none" {
            continue
        }
        // Without an IdentityFile setting ssh lists every default key name, so
        // keep only real files. A path with a % token cannot be checked here.
        if key == "identityfile" && !strings.Contains(value, "%") && !exists(expandHome(value, home)) {
            continue
        }
        values[key] = append(values[key], value)
    }

    var fields []field
    for _, shown := range shownFields {
        for _, value := range values[shown.key] {
            fields = append(fields, field{shown.name, value})
        }
    }
    return fields
}

func fileExists(path string) bool {
    _, err := os.Stat(path)
    return err == nil
}
