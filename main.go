package main

import (
	"flag"
)

func main() {
	var directory, email string

	flag.StringVar(&directory, "add", "", "add a new directory to scan for git repositories")
	flag.StringVar(&email, "email", "your@email.com", "the email of the author to scan")
	flag.Parse()

	if directory != "" {
		scan(directory)
	}

	stats(email)
}
