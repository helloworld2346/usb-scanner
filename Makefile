BINARY      := scanner  
WIN_BINARY  := scanner.exe  
BUILD_DIR   := build/bin  
export CGO_ENABLED=0  
  
.PHONY: dev build-win build-mac test tidy clean tools release
  
## dev: chạy wails dev (hot reload frontend + backend)  
dev:  
	wails dev  
  
## build-win: cross-build Windows amd64 -> build/bin/scanner.exe  
build-win:  
	wails build -platform windows/amd64 -clean -o $(WIN_BINARY)  
  
## build-mac: build macOS app  
build-mac:  
	wails build -platform darwin/universal -clean  
  
## test: chạy unit test  
test:  
	go test ./...  
  
## tidy: go mod tidy + frontend install  
tidy:  
	go mod tidy  
	cd frontend && npm install  
  
## tools: đóng gói tools.dat từ tools/ (tesseract.exe, pdftoppm.exe, tessdata/)  
tools:  
	cd tools && zip -r ../tools.dat . && cd ..  
  
## clean: xóa build artifacts  
clean:  
	rm -rf $(BUILD_DIR) tmp scanner/tmp  

## verify: build + vet + cross-compile check nhanh  
verify:  
	go build ./...  
	go vet ./...  
	GOOS=windows GOARCH=amd64 go build ./internal/...  
	@echo "Ok bro !!!"  

release:  
	go build ./...  
	GOOS=windows GOARCH=amd64 go build ./...  
	wails build -platform windows/amd64 -clean -o $(WIN_BINARY)  
	@echo "Done: $(BUILD_DIR)/$(WIN_BINARY)"  