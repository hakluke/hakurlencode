package main

import (
	"bufio"
	"bytes"
	"strings"
	"testing"
)

func TestDefaultEncodeUsesPlusForSpaces(t *testing.T) {
	if got := encodeLine("hello world", false); got != "hello+world" {
		t.Fatalf("default encode: got %q, want %q", got, "hello+world")
	}
}

func TestPathEncodeUsesPercent20ForSpaces(t *testing.T) {
	if got := encodeLine("hello world", true); got != "hello%20world" {
		t.Fatalf("path encode: got %q, want %q", got, "hello%20world")
	}
}

func TestDefaultDecodePlusAsSpace(t *testing.T) {
	got, err := decodeLine("hello+world", false)
	if err != nil {
		t.Fatal(err)
	}
	if got != "hello world" {
		t.Fatalf("default decode: got %q, want %q", got, "hello world")
	}
}

func TestPathDecodeLeavesPlus(t *testing.T) {
	got, err := decodeLine("hello+world", true)
	if err != nil {
		t.Fatal(err)
	}
	if got != "hello+world" {
		t.Fatalf("path decode: got %q, want %q", got, "hello+world")
	}
}

func TestDecodeSkipsBadlyEncodedLine(t *testing.T) {
	input := "good%21\nbad%ZZ\nafter%21\n"
	var stdout, stderr bytes.Buffer
	decode(*bufio.NewScanner(strings.NewReader(input)), false, &stdout, &stderr)

	if got := stdout.String(); got != "good!\nafter!\n" {
		t.Fatalf("stdout: got %q, want remaining valid lines", got)
	}
	if !strings.Contains(stderr.String(), "bad%ZZ") {
		t.Fatalf("stderr should report the skipped line, got %q", stderr.String())
	}
}

func TestPathDecodeSkipsBadlyEncodedLine(t *testing.T) {
	input := "hello%20world\nbad%ZZ\nok%21\n"
	var stdout, stderr bytes.Buffer
	decode(*bufio.NewScanner(strings.NewReader(input)), true, &stdout, &stderr)

	if got := stdout.String(); got != "hello world\nok!\n" {
		t.Fatalf("stdout: got %q, want remaining valid lines", got)
	}
	if !strings.Contains(stderr.String(), "bad%ZZ") {
		t.Fatalf("stderr should report the skipped line, got %q", stderr.String())
	}
}
