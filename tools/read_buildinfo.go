// Hosted inventory helper. Read a bounded ELF image from stdin without
// creating or executing a file from the downloaded bundle.
package main

import (
	"bytes"
	"debug/buildinfo"
	"encoding/json"
	"io"
	"os"
)

type module struct {
	Path, Version, Sum string
}

type build struct {
	Compiler, Command, Module, OS, Arch, Revision, Modified string
	Dependencies                                           []module
}

func main() {
	const limit = 128 << 20
	blob, err := io.ReadAll(io.LimitReader(os.Stdin, limit+1))
	if err != nil || len(blob) > limit {
		os.Exit(1)
	}
	info, err := buildinfo.Read(bytes.NewReader(blob))
	if err != nil || info.Main.Replace != nil {
		os.Exit(1)
	}
	record := build{
		Compiler:     info.GoVersion,
		Command:      info.Path,
		Module:       info.Main.Path,
		Dependencies: []module{},
	}
	for _, v := range info.Settings {
		switch v.Key {
		case "GOOS":
			record.OS = v.Value
		case "GOARCH":
			record.Arch = v.Value
		case "vcs.revision":
			record.Revision = v.Value
		case "vcs.modified":
			record.Modified = v.Value
		}
	}
	for _, d := range info.Deps {
		if d.Replace != nil {
			os.Exit(1)
		}
		record.Dependencies = append(record.Dependencies, module{d.Path, d.Version, d.Sum})
	}
	if json.NewEncoder(os.Stdout).Encode(record) != nil {
		os.Exit(1)
	}
}
