package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/aryansrivastava/venn/internal/cas"
	"github.com/aryansrivastava/venn/internal/hash"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: buildctl <directory> not provided as a argument")
		os.Exit(1)
	}

	cacheDir, err2 := os.UserCacheDir()
	if err2 != nil {
		fmt.Println("ERR in finding user directory", err2)
		os.Exit(1)
	}

	casDir := filepath.Join(cacheDir, "venn", "cas")

	store, err3 := cas.New(casDir)

	if err3 != nil {
		fmt.Println("failed to create store", err3)
	}

	root := os.Args[1]
	digest, err := hash.HashDirectoryTree(root)
	if err != nil {
		fmt.Println("failed to create store", err)
	}
	has, err := store.Has(digest)
	if has {
		fmt.Printf("[CACHE HIT] %s\n", digest)
	} else {
		fmt.Printf("[CACHE MISS] %s\n", digest)

		fmt.Println("Running build and saving artifact to CAS...")
		buildOutput := []byte("simulated compiled binary output for " + digest)

		err := store.Put(digest, bytes.NewReader(buildOutput))
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to save artifact to cache: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Saved to cache successfully!")
	}
}
