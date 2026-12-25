package main

import (
    "errors"
    "io/fs"
    "os"
    "path/filepath"
    "slices"
    "testing"
)

func write(t *testing.T, path, text string) {
    t.Helper()
    if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
        t.Fatal(err)
    }
    if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
        t.Fatal(err)
    }
}

func TestLoadHosts(t *testing.T) {
    home := t.TempDir()
    sshDir := filepath.Join(home, ".ssh")
    config := filepath.Join(sshDir, "config")
    t.Setenv("PSSH_TEST_DIR", filepath.Join(home, "env"))

    write(t, config, `
# Host commented
Include conf.d/*.conf missing.conf
Include ~/extra ${PSSH_TEST_DIR}/hosts
Host web web-alt *.example.com !bad db?
    HostName 192.0.2.1
hOsT=equals
Host = spaced
Host "quoted" web # trailing comment
HostName not-a-host
Host *
    User nobody
`)
    write(t, filepath.Join(sshDir, "conf.d", "b.conf"), "Host second\n")
    write(t, filepath.Join(sshDir, "conf.d", "a.conf"), "Host first\r\n")
    write(t, filepath.Join(home, "extra"), "Host extra")
    write(t, filepath.Join(home, "env", "hosts"), "Host fromenv\n")

    got, err := loadHosts(config, home, sshDir)
    if err != nil {
        t.Fatal(err)
    }
    want := []string{"first", "second", "extra", "fromenv", "web", "web-alt", "equals", "spaced", "quoted"}
    if !slices.Equal(got, want) {
        t.Errorf("got %q, want %q", got, want)
    }
}

func TestLoadHostsErrors(t *testing.T) {
    home := t.TempDir()
    if _, err := loadHosts(filepath.Join(home, "none"), home, home); !errors.Is(err, fs.ErrNotExist) {
        t.Errorf("missing file: got %v", err)
    }
    loop := filepath.Join(home, "loop")
    write(t, loop, "Include loop\n")
    if _, err := loadHosts(loop, home, home); err == nil {
        t.Error("an Include loop must be an error")
    }
}
