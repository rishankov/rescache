package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

const usage = `rescach caches HTTP JSON responses by request hash.

usage: rescach --dir DIR --ttl DURATION <command> [args]

commands:
  put KEY      read a body from stdin and store it
  get KEY      print the stored body
  list         print live digests with expiry
  prune        drop expired entries
  purge        remove every entry
`

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "rescach:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("rescach", flag.ContinueOnError)
	fs.SetOutput(stdout)
	dir := fs.String("dir", "cache", "cache directory")
	ttl := fs.Duration("ttl", 10*time.Minute, "entry lifetime")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rest := fs.Args()
	if len(rest) == 0 {
		fmt.Fprint(stdout, usage)
		return nil
	}
	cache, err := Open(*dir, *ttl)
	if err != nil {
		return err
	}
	switch rest[0] {
	case "put":
		if len(rest) != 2 {
			return fmt.Errorf("put needs exactly one key")
		}
		body, err := io.ReadAll(io.LimitReader(stdin, 4<<20))
		if err != nil {
			return err
		}
		entry, err := cache.Put(rest[1], strings.TrimRight(string(body), "\n"))
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "%s stored, expires %s\n", entry.Digest, entry.Expires.UTC().Format(time.RFC3339))
		return nil
	case "get":
		if len(rest) != 2 {
			return fmt.Errorf("get needs exactly one key")
		}
		entry, err := cache.Get(rest[1])
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, entry.Body)
		return nil
	case "list":
		for _, e := range cache.List() {
			fmt.Fprintf(stdout, "%s\t%s\t%s\n", e.Digest, e.Expires.UTC().Format(time.RFC3339), e.Key)
		}
		return nil
	case "prune":
		fmt.Fprintf(stdout, "pruned %d entries\n", cache.Prune())
		return nil
	case "purge":
		if err := cache.Purge(); err != nil {
			return err
		}
		fmt.Fprintln(stdout, "cache cleared")
		return nil
	default:
		return fmt.Errorf("unknown command %q", rest[0])
	}
}
