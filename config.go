package main

import (
    "bufio"
    "errors"
    "io/fs"
    "os"
    "path/filepath"
    "regexp"
    "strings"
)

// maxIncludeDepth is the nesting limit that OpenSSH uses for Include.
const maxIncludeDepth = 16

var envVar = regexp.MustCompile(`\$\{([^}]+)\}`)

// loadHosts returns the host aliases that the config at path declares, in file
// order and without duplicates. Patterns (*, ?, !) are not hosts and are left out.
// Relative Include paths are resolved against sshDir, as OpenSSH does.
func loadHosts(path, home, sshDir string) ([]string, error) {
    var hosts []string
    seen := map[string]bool{}

    var read func(path string, depth int) error
    read = func(path string, depth int) error {
        file, err := os.Open(path)
        if err != nil {
            return err
        }
        defer file.Close()

        scanner := bufio.NewScanner(file)
        for scanner.Scan() {
            keyword, args := parseLine(scanner.Text())
            switch keyword {
            case "host":
                for _, alias := range args {
                    if alias == "" || strings.ContainsAny(alias, "*?!") || seen[alias] {
                        continue
                    }
                    seen[alias] = true
                    hosts = append(hosts, alias)
                }
            case "include":
                if depth >= maxIncludeDepth {
                    return errors.New(path + "：Include 巢狀層數過多")
                }
                for _, pattern := range args {
                    // Like OpenSSH, ignore an Include that matches nothing.
                    matches, _ := filepath.Glob(includePath(pattern, home, sshDir))
                    for _, match := range matches {
                        if err := read(match, depth+1); err != nil && !errors.Is(err, fs.ErrNotExist) {
                            return err
                        }
                    }
                }
            }
        }
        return scanner.Err()
    }

    err := read(path, 0)
    return hosts, err
}

func includePath(pattern, home, sshDir string) string {
    pattern = envVar.ReplaceAllStringFunc(pattern, func(ref string) string {
        return os.Getenv(envVar.FindStringSubmatch(ref)[1])
    })
    pattern = expandHome(pattern, home)
    if !filepath.IsAbs(pattern) {
        pattern = filepath.Join(sshDir, pattern)
    }
    return pattern
}

func expandHome(path, home string) string {
    if rest, ok := strings.CutPrefix(path, "~/"); ok {
        return filepath.Join(home, rest)
    }
    return path
}

// parseLine splits a config line into its lower-case keyword and its arguments.
// Both "Keyword value" and "Keyword=value" are valid.
func parseLine(line string) (string, []string) {
    line = strings.TrimSpace(line)
    if line == "" || line[0] == '#' {
        return "", nil
    }
    end := strings.IndexAny(line, " \t=")
    if end < 0 {
        return strings.ToLower(line), nil
    }
    rest := strings.TrimLeft(line[end:], " \t")
    rest = strings.TrimPrefix(rest, "=")
    return strings.ToLower(line[:end]), splitArgs(rest)
}

// splitArgs splits on blanks, honours quotes and backslash escapes, and stops
// at a comment.
func splitArgs(text string) []string {
    var args []string
    var current strings.Builder
    var quote byte
    inArg := false

    for i := 0; i < len(text); i++ {
        c := text[i]
        switch {
        case c == '\\' && i+1 < len(text) && (strings.IndexByte(`"'\`, text[i+1]) >= 0 || quote == 0 && text[i+1] == ' '):
            i++
            current.WriteByte(text[i])
            inArg = true
        case quote != 0:
            if c == quote {
                quote = 0
            } else {
                current.WriteByte(c)
            }
        case c == '"' || c == '\'':
            quote = c
            inArg = true
        case c == ' ' || c == '\t':
            if inArg {
                args = append(args, current.String())
                current.Reset()
                inArg = false
            }
        case c == '#' && !inArg:
            return args
        default:
            current.WriteByte(c)
            inArg = true
        }
    }
    if inArg {
        args = append(args, current.String())
    }
    return args
}
