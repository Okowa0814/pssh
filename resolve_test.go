package main

import (
    "slices"
    "testing"
)

func TestParseResolved(t *testing.T) {
    output := `host web
user alice
hostname 192.0.2.1
port 2222
proxyjump none
identityfile ~/.ssh/id_rsa
identityfile ~/.ssh/work key
identityfile ~/.ssh/%h
localforward 8080 [localhost]:80
localforward 8081 [localhost]:81
`
    exists := func(path string) bool { return path == "/home/alice/.ssh/work key" }
    got := parseResolved(output, "/home/alice", exists)
    want := []field{
        {"HostName", "192.0.2.1"},
        {"User", "alice"},
        {"Port", "2222"},
        {"IdentityFile", "~/.ssh/work key"},
        {"IdentityFile", "~/.ssh/%h"},
        {"LocalForward", "8080 [localhost]:80"},
        {"LocalForward", "8081 [localhost]:81"},
    }
    if !slices.Equal(got, want) {
        t.Errorf("got %q, want %q", got, want)
    }
}

func TestSSHArgs(t *testing.T) {
    if got, want := sshArgs("web"), []string{"--", "web"}; !slices.Equal(got, want) {
        t.Errorf("got %q, want %q", got, want)
    }
    if got, want := sshArgs("-web", "-G"), []string{"-G", "--", "-web"}; !slices.Equal(got, want) {
        t.Errorf("got %q, want %q", got, want)
    }
}
