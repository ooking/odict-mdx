package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
)

const dictionaryTitle = "oDict 英汉词典"

func fileHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	_, err = io.Copy(h, f)
	return fmt.Sprintf("%x", h.Sum(nil)), err
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 || (args[0] != "sample" && args[0] != "sync") {
		return errors.New("usage: odict-mdx sample|sync [flags]")
	}
	sample := args[0] == "sample"
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	env := fs.String("env", "", "project dotenv file (default: .env if present)")
	dir := fs.String("dir", "dist", "output directory")
	packer := fs.String("packer", ".venv/bin/mdict", "mdict-utils executable")
	style := fs.String("css", "styles/ODict.css", "stylesheet to publish beside the MDX")
	var limit any
	var n int
	if sample {
		fs.IntVar(&n, "limit", 100, "number of eligible headwords")
	}
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected arguments")
	}
	name := "ODict"
	if sample {
		if n < 1 {
			return errors.New("limit must be positive")
		}
		limit = int64(n)
		name += ".sample"
	}
	if err := os.MkdirAll(*dir, 0755); err != nil {
		return err
	}
	css, err := os.ReadFile(*style)
	if err != nil {
		return err
	}
	target := filepath.Join(*dir, name+".mdx")
	lock, err := os.OpenFile(target+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("cannot lock output: %w", err)
	}
	tmp, err := os.MkdirTemp(*dir, ".export-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	source := filepath.Join(tmp, "entries.txt")
	f, err := os.Create(source)
	if err != nil {
		return err
	}
	h := sha256.New()
	io.WriteString(h, "mdx-key-header-v2\x00"+dictionaryTitle+"\x00")
	count, err := export(ctx, *env, limit, io.MultiWriter(f, h))
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if count == 0 {
		return errors.New("no eligible entries; cannot pack an empty dictionary")
	}
	digest := fmt.Sprintf("%x", h.Sum(nil))
	state := target + ".sha256"
	old, err := os.ReadFile(state)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	fields := strings.Fields(string(old))
	if len(fields) == 2 && fields[0] == digest {
		current, err := fileHash(target)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if current == fields[1] {
			if err = publishStyle(css, *dir, tmp); err != nil {
				return err
			}
			fmt.Printf("unchanged: %s (%d entries)\n", target, count)
			return nil
		}
	}
	title := filepath.Join(tmp, "title.html")
	if err = os.WriteFile(title, []byte(dictionaryTitle), 0600); err != nil {
		return err
	}
	packed := filepath.Join(tmp, "output.mdx")
	cmd := exec.CommandContext(ctx, *packer, "--title", title, "-a", source, packed)
	cmd.Stderr = os.Stderr
	if err = cmd.Run(); err != nil {
		return fmt.Errorf("pack: %w", err)
	}
	info, err := os.Stat(packed)
	if err != nil {
		return err
	}
	if info.Size() == 0 {
		return errors.New("packer produced empty output")
	}
	if err = normalizeKeyHeader(packed); err != nil {
		return err
	}
	sum, err := fileHash(packed)
	if err != nil {
		return err
	}
	manifest := filepath.Join(tmp, "hashes")
	if err = os.WriteFile(manifest, []byte(digest+" "+sum+"\n"), 0600); err != nil {
		return err
	}
	if err = publishStyle(css, *dir, tmp); err != nil {
		return err
	}
	if err = os.Rename(packed, target); err != nil {
		return err
	}
	if err = os.Rename(manifest, state); err != nil {
		return err
	}
	fmt.Printf("updated: %s (%d entries)\n", target, count)
	return nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
