// Command pssh lists the hosts in the SSH config and connects to the chosen one.
package main

import (
    "errors"
    "flag"
    "fmt"
    "io/fs"
    "os"
    "os/exec"
    "path/filepath"

    tea "charm.land/bubbletea/v2"
)

func main() {
    code, err := run()
    if err != nil {
        fmt.Fprintln(os.Stderr, "pssh："+err.Error())
        os.Exit(1)
    }
    os.Exit(code)
}

// run returns the exit code of the last ssh session.
func run() (int, error) {
    flag.Usage = func() {
        fmt.Fprintln(flag.CommandLine.Output(), "用法：pssh")
    }
    flag.Parse()
    if flag.NArg() > 0 {
        flag.Usage()
        os.Exit(2)
    }

    home, err := os.UserHomeDir()
    if err != nil {
        return 0, err
    }
    sshPath, err := exec.LookPath("ssh")
    if err != nil {
        return 0, errors.New("找不到 ssh，請先安裝 openssh")
    }

    sshDir := filepath.Join(home, ".ssh")
    path := filepath.Join(sshDir, "config")
    hosts, err := loadHosts(path, home, sshDir)
    if errors.Is(err, fs.ErrNotExist) {
        return 0, fmt.Errorf("找不到 SSH 設定檔 %s", path)
    }
    if err != nil {
        return 0, fmt.Errorf("無法讀取 SSH 設定：%w", err)
    }
    if len(hosts) == 0 {
        return 0, fmt.Errorf("%s 裡沒有可連線的 Host", path)
    }

    panel := newModel(hosts, func(alias string) ([]field, error) {
        return resolveHost(sshPath, alias, home)
    })
    for {
        result, err := tea.NewProgram(panel).Run()
        if err != nil {
            return 0, err
        }
        panel = result.(model)
        alias := panel.chosen
        if alias == "" {
            return 0, nil
        }

        state, err := connect(sshPath, sshArgs(alias))
        if err != nil {
            return 0, err
        }
        code := exitCode(state)
        if !cancelled(state) && (code != connectionFailed || !waitForKey(alias)) {
            return code, nil
        }
        panel = panel.reopened()
    }
}
