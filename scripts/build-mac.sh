#!/usr/bin/env bash  
set -euo pipefail  
export CGO_ENABLED=0  
wails build -platform windows/amd64 -clean -o scanner.exe  
echo "Output: build/bin/scanner.exe"  
