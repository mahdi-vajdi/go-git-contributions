package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"os/user"
	"strings"
)

func scan(directory string) {
	fmt.Println("Found directories:")
	filePath := getDotFilePath()
	repositories := recScanDirectory(directory)
	addNewSliceElementToFile(filePath, repositories)
	fmt.Println("Successfully Added")
}

func recScanDirectory(directory string) []string {
	return scanGitDirectories(make([]string, 0), directory)
}

func scanGitDirectories(directories []string, directory string) []string {
	directory = strings.TrimPrefix(directory, "/")

	d, err := os.Open(directory)
	if err != nil {
		log.Fatal(err)
	}

	files, err := d.Readdir(-1)
	d.Close()
	if err != nil {
		log.Fatal(err)
	}

	var path string

	for _, file := range files {
		if file.IsDir() {
			path = directory + "/" + file.Name()
			if file.Name() == ".git" {
				path = strings.TrimSuffix(path, "/.git")
				fmt.Println(path)
				directories = append(directories, path)
				continue
			}
			if file.Name() == "vendor" || file.Name() == "node_modules" {
				continue
			}
		}
	}

	return directories
}

func getDotFilePath() string {
	usr, err := user.Current()
	if err != nil {
		log.Fatal(err)
	}

	dotfile := usr.HomeDir + "/.gogitlocalstats"

	return dotfile
}

func addNewSliceElementToFile(filePath string, newRepos []string) {
	existingRepos := parseFileLinesToSlice(filePath)
	repos := joinSlices(newRepos, existingRepos)
	dumpStringSlicesToFiles(repos, filePath)
}

func parseFileLinesToSlice(filePath string) []string {
	f := openFile(filePath)
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		if err != io.EOF {
			panic(err)
		}
	}

	return lines
}

func openFile(filePath string) *os.File {
	f, err := os.OpenFile(filePath, os.O_RDONLY|os.O_CREATE, 0644)
	if err != nil {
		if os.IsNotExist(err) {
			_, err = os.Create(filePath)
			if err != nil {
				panic(err)
			}
		} else {
			panic(err)
		}
	}

	return f
}

func joinSlices(new []string, existing []string) []string {
	for _, v := range new {
		if !sliceContains(existing, v) {
			existing = append(existing, v)
		}
	}
	return existing
}

func sliceContains(slice []string, value string) bool {
	for _, v := range slice {
		if v == value {
			return true
		}
	}
	return false
}

func dumpStringSlicesToFiles(repos []string, filePath string) {
	content := strings.Join(repos, "\n")
	os.WriteFile(filePath, []byte(content), 0644)

}
