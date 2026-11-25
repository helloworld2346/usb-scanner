package main  
  
import "embed"  
  
//go:embed rules/*.json  
var rulesFS embed.FS  
  
var rulesEmbed = map[string][]byte{}  