package main

import (
	"fmt"
	"os"
	"path"
)

const (
	GRAY = 90
	RED = 31
	GREEN = 32
	YELLOW = 33
	BLUE = 34
)

var SIZE_LABELS = []string{"B", "KB", "MB", "GB", "TB", "PB", "EB"}

func colorize(color int, text string) string {
	return fmt.Sprintf("\033[%dm%s\033[0m", color, text)
}

func getFileSize(file os.DirEntry) int64 {
	info, err := file.Info()
	if err != nil {
		return 0
	}
	return info.Size()
}

func formatBytes(bytes int64) string {
	ctr := 0
	size := float32(bytes)
	for size > 1024 && ctr < len(SIZE_LABELS) - 1{
		ctr++
		size = size / 1024
	}

	if ctr < 3 {
		return fmt.Sprintf("%.f%s", size, SIZE_LABELS[ctr])
	} else {
		return fmt.Sprintf("%.2f%s", size, SIZE_LABELS[ctr])
	}
}

func listDirectory(current string, level uint8, mask uint64) error {
	if level > 62 {
		fmt.Println("Maximum depth exceeded, sry :(")
		return nil
	}

	entries, err := os.ReadDir(current)
	if err != nil {
		return err
	}

	for i, file := range entries {
		var line string

		isLastChild := i == len(entries) - 1
		var tmpMask uint64 = 1
		for range level {
			if tmpMask & mask == 0 {
				line += "    "
			} else {
				line += colorize(GRAY, "│   ")
			}
			tmpMask = tmpMask << 1
		}

		var childMask uint64 = mask
		if isLastChild {
			line += colorize(GRAY, "└───")
		} else {
			childMask = childMask | (1 << level)
			line += colorize(GRAY, "├───")
		}

		line += file.Name()
		line += colorize(GREEN, " - " + formatBytes(getFileSize(file)))

		fmt.Println(line)
		if file.IsDir() {
			listDirectory(path.Join(current, file.Name()), level + 1, childMask)
		} 
	}

	return nil
}

func main() {
	rootPath := "."
	if len(os.Args) >= 2 {
		rootPath = os.Args[1]
	}
	listDirectory(rootPath, 0, 0)
}
