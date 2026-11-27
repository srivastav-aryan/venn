package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/aryansrivastava/venn/internal/cas"
	"github.com/aryansrivastava/venn/internal/hash"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: buildctl <directory>")
		os.Exit(1)
	}

	root := os.Args[1]

	cacheDir, err := os.UserCacheDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error finding cache dir: %v\n", err)
		os.Exit(1)
	}

	casDir := filepath.Join(cacheDir, "venn", "cas")
	store, err := cas.New(casDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error initializing CAS store: %v\n", err)
		os.Exit(1)
	}

	digest, err := hash.HashDirectoryTree(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error computing directory identity: %v\n", err)
		os.Exit(1)
	}

	has, err := store.Has(digest)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error checking cache: %v\n", err)
		os.Exit(1)
	}

	if has {
		fmt.Printf("[CACHE HIT] %s\n", digest)
		rc, err := store.Get(digest)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error reading cached artifact: %v\n", err)
			os.Exit(1)
		}
		defer rc.Close()

		data, err := io.ReadAll(rc)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error streaming cached artifact: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Retrieved artifact (%d bytes): %s\n", len(data), string(data))
	} else {
		fmt.Printf("[CACHE MISS] %s\n", digest)
		fmt.Println("Running build and saving artifact to CAS...")

		buildOutput := []byte("compiled binary artifact for " + digest)
		err := store.Put(digest, bytes.NewReader(buildOutput))
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to save artifact to cache: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Saved to cache successfully!")
	}
}
