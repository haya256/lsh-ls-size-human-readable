package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

func humanSize(b int64) string {
	const (
		KB = 1024
		MB = 1024 * KB
		GB = 1024 * MB
	)
	switch {
	case b >= GB:
		return fmt.Sprintf("%.1fG", float64(b)/float64(GB))
	case b >= MB:
		return fmt.Sprintf("%.1fM", float64(b)/float64(MB))
	case b >= KB:
		return fmt.Sprintf("%.1fK", float64(b)/float64(KB))
	default:
		return fmt.Sprintf("%dB", b)
	}
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Printf("lsh v1.0.0\n")
		fmt.Printf("Go:  %s\n", runtime.Version())
		fmt.Printf("OS:  %s/%s\n", runtime.GOOS, runtime.GOARCH)
		return
	}

	dir := "."
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "lsh: %v\n", err)
		os.Exit(1)
	}

	var dirs, files []os.DirEntry
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if e.IsDir() {
			dirs = append(dirs, e)
		} else {
			files = append(files, e)
		}
	}

	sort.Slice(dirs, func(i, j int) bool { return dirs[i].Name() < dirs[j].Name() })
	sort.Slice(files, func(i, j int) bool { return files[i].Name() < files[j].Name() })

	for _, e := range dirs {
		info, err := e.Info()
		if err != nil {
			continue
		}
		fmt.Printf("%-10s  %-30s  %6s  %s\n",
			info.Mode().String(),
			e.Name()+"/",
			"",
			info.ModTime().Format("2006-01-02"),
		)
	}

	for _, e := range files {
		info, err := e.Info()
		if err != nil {
			continue
		}
		name := e.Name()
		// シンボリックリンクは -> で示す
		if info.Mode()&os.ModeSymlink != 0 {
			target, _ := os.Readlink(filepath.Join(dir, name))
			name = name + " -> " + target
		}
		fmt.Printf("%-10s  %-30s  %6s  %s\n",
			info.Mode().String(),
			name,
			humanSize(info.Size()),
			info.ModTime().Format("2006-01-02"),
		)
	}
}
