// Command house-cycles builds the long-run Australian housing dataset
// published under content/blog/data/housing-cycles.
//
// Usage:
//
//	go run ./cmd/house-cycles -root .
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/shanehull/shanehull.com/internal/housecycles"
)

const (
	outPath   = "content/blog/data/housing-cycles/annual.csv"
	embedPath = "internal/data/housing_cycles.csv"
)

func main() {
	root := flag.String("root", ".", "repository root")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	res, err := housecycles.Fetch(ctx)
	if err != nil {
		log.Fatal(err)
	}

	annualPath := filepath.Join(*root, outPath)
	dir := filepath.Dir(annualPath)
	files := []struct {
		path string
		data []byte
	}{
		{annualPath, res.Annual},
		{filepath.Join(*root, embedPath), res.Annual},
		{filepath.Join(dir, "phases.csv"), res.Phases},
		{filepath.Join(dir, "cycles.csv"), res.Cycles},
		{filepath.Join(dir, "robustness.csv"), res.Robustness},
	}
	for _, file := range files {
		if err := os.MkdirAll(filepath.Dir(file.path), 0o755); err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(file.path, file.data, 0o644); err != nil {
			log.Fatal(err)
		}
		fmt.Println("wrote", file.path)
	}
}
