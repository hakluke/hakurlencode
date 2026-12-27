package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
)

func main() {
	decodeBool := flag.Bool("d", false, "URL decode, instead of encoding")
	pathBool := flag.Bool("path", false, "path encoding: use %20 for spaces instead of +")
	flag.Parse()

	s := bufio.NewScanner(os.Stdin)

	if *decodeBool {
		decode(*s, *pathBool, os.Stdout, os.Stderr)
	} else {
		encode(*s, *pathBool, os.Stdout)
	}

}

func encodeLine(line string, path bool) string {
	if path {
		return url.PathEscape(line)
	}
	return url.QueryEscape(line)
}

func decodeLine(line string, path bool) (string, error) {
	if path {
		return url.PathUnescape(line)
	}
	return url.QueryUnescape(line)
}

func decode(s bufio.Scanner, path bool, stdout, stderr io.Writer) {
	for s.Scan() {
		value, err := decodeLine(s.Text(), path)
		if err != nil {
			fmt.Fprintf(stderr, "skipping badly encoded line %q: %v\n", s.Text(), err)
			continue
		}
		fmt.Fprintln(stdout, value)
	}
}

func encode(s bufio.Scanner, path bool, stdout io.Writer) {
	for s.Scan() {
		fmt.Fprintln(stdout, encodeLine(s.Text(), path))
	}
}
