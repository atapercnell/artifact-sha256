package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

func snapshot(root string) (map[string]string, error) {
	info, err := os.Lstat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s: expected a directory", root)
	}

	files := make(map[string]string)
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()
		digest := sha256.New()
		if _, err := io.Copy(digest, file); err != nil {
			return err
		}
		files[filepath.ToSlash(relative)] = fmt.Sprintf("%x", digest.Sum(nil))
		return nil
	})
	return files, err
}

func verify(root, manifest string) (bool, error) {
	raw, err := os.ReadFile(manifest)
	if err != nil {
		return false, err
	}
	var expected map[string]string
	if err := json.Unmarshal(raw, &expected); err != nil {
		return false, err
	}
	if expected == nil {
		return false, fmt.Errorf("manifest must be a JSON object")
	}
	actual, err := snapshot(root)
	if err != nil {
		return false, err
	}

	var changes []string
	for path, digest := range expected {
		current, exists := actual[path]
		if !exists {
			changes = append(changes, "missing\t"+path)
		} else if current != digest {
			changes = append(changes, "changed\t"+path)
		}
	}
	for path := range actual {
		if _, exists := expected[path]; !exists {
			changes = append(changes, "added\t"+path)
		}
	}
	if len(changes) == 0 {
		fmt.Printf("Verified %d files.\n", len(actual))
		return true, nil
	}
	sort.Strings(changes)
	for _, change := range changes {
		fmt.Println(change)
	}
	return false, nil
}

func run(args []string) (int, error) {
	switch {
	case len(args) == 2 && args[0] == "snapshot":
		files, err := snapshot(args[1])
		if err != nil {
			return 2, err
		}
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(files); err != nil {
			return 2, err
		}
	case len(args) == 3 && args[0] == "verify":
		ok, err := verify(args[1], args[2])
		if err != nil {
			return 2, err
		}
		if !ok {
			return 1, nil
		}
	default:
		return 2, fmt.Errorf("usage: artifact-sha256 snapshot ROOT | verify ROOT MANIFEST")
	}
	return 0, nil
}

func main() {
	status, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(status)
}
