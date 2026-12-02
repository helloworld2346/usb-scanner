package main

import (
	"embed"
	"io/fs"
	"log"
)

//go:embed rules/*.json
var rulesFS embed.FS

var rulesEmbed = loadRulesEmbed()

func loadRulesEmbed() map[string][]byte {
	out := map[string][]byte{}
	entries, err := fs.ReadDir(rulesFS, "rules")
	if err != nil {
		log.Printf("rules embed: %v", err)
		return out
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := rulesFS.ReadFile("rules/" + e.Name())
		if err != nil {
			log.Printf("rules embed %s: %v", e.Name(), err)
			continue
		}
		out[e.Name()] = data
	}
	return out
}
