# hakurlencode
(en|de)code urls from the CLI

# Installation

```
go install github.com/hakluke/hakurlencode@latest
```

# Usage

Pipe into the tool with no options to encode, for decoding, add `-d`.
Use `-path` to encode or decode with path rules, so spaces become `%20` instead of `+`.
A badly encoded line is reported on stderr and skipped; later lines are still processed.

```
~$ echo "test!" | hakurlencode
test%21
~$ echo "test%21" | hakurlencode -d
test!
~$ echo "hello world" | hakurlencode
hello+world
~$ echo "hello world" | hakurlencode -path
hello%20world
~$ echo "hello%20world" | hakurlencode -d -path
hello world
```
