.PHONY: help dev build test lint clean deploy docker migrate install-deps version cross-build release cloc

# Define variables
APP_NAME := query-web3
GO_MODULE := query-web3
VERSION := $(shell git describe --tags --always --dirty)
BUILD_TIME := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
COMMIT_HASH := $(shell git rev-parse --short HEAD)

# Cross-platform compilation targets
PLATFORMS = linux/amd64 linux/arm64 darwin/amd64 windows/amd64
TEMP = $(subst /, ,$@)
OS = $(word 1, $(TEMP))
ARCH = $(word 2, $(TEMP))

# Cross-platform compilation
cross-build: $(PLATFORMS)

# Help information
help:
	@printf "\033[36mUsage: make [target]\033[0m\n"
	@echo ""
	@printf "\033[36mTargets:\033[0m\n"
	@awk '/^[a-zA-Z\-_0-9]+:/ { \
		helpMessage = match(lastLine, /^## (.*)/); \
		if (helpMessage) { \
			helpCommand = substr($$1, 0, index($$1, ":")-1); \
			helpMessage = substr(lastLine, RSTART + 3, RLENGTH); \
			printf "  \033[33m%-20s\033[0m %s\n", helpCommand, helpMessage; \
		} \
	} \
	{ lastLine = $$0 }' $(MAKEFILE_LIST)

## Start development environment
dev:
	@echo "Starting development environment..."
	@echo "Starting backend server..."
	cd . && go run cmd/server/main.go &
	@echo "Starting frontend development server..."
	cd ui && pnpm dev

## Update dependencies
update:
	@echo "Updating backend and frontend dependencies..."
	cd cmd/cli && go get -u && go mod tidy
	cd cmd/server && go get -u && go mod tidy
	cd ui && pnpm up

## Build backend server
build-server:
	@echo "Building backend server..."
	cd . && \
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
		-ldflags "-X $(GO_MODULE)/internal/config.Version=$(VERSION) \
				  -X $(GO_MODULE)/internal/config.BuildTime=$(BUILD_TIME) \
				  -X $(GO_MODULE)/internal/config.Commit=$(COMMIT_HASH)" \
		-o bin/qw3web cmd/server/main.go

## Build CLI tool
build-cli:
	@echo "Building CLI tool..."
	cd . && \
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
		-ldflags "-X $(GO_MODULE)/internal/config.Version=$(VERSION) \
				  -X $(GO_MODULE)/internal/config.BuildTime=$(BUILD_TIME) \
				  -X $(GO_MODULE)/internal/config.Commit=$(COMMIT_HASH)" \
		-o bin/qw3cli cmd/cli/main.go

## Build frontend
build-frontend:
	@echo "Building frontend..."
	cd ui && pnpm build

## Build all components
build: build-server build-cli build-frontend

## Run all tests
test:
	@echo "Running backend tests..."
	cd . && go test ./... -v
	@echo "Running frontend tests..."
	cd ui && pnpm test

## Run code linting
lint:
	@echo "Running Go code linting..."
	cd . && golangci-lint run
	@echo "Running frontend code linting..."
	cd ui && pnpm lint

## Clean build files
clean:
	@echo "Cleaning build files..."
	rm -rf bin
	rm -rf dist
	rm -rf ui/dist
	rm -rf ui/node_modules

## Deploy to production
deploy:
	@echo "Deploying to production..."
	@echo "Please configure your deployment script"

## Build Docker image
docker:
	@echo "Building Docker image..."
	docker build -t $(APP_NAME):$(VERSION) .

## Run database migration
migrate:
	@echo "Running database migration..."
	cd . && go run cmd/cli/main.go migrate

## Install development dependencies
install-deps:
	@echo "Installing backend dependencies..."
	cd . && go mod download
	@echo "Installing frontend dependencies..."
	cd ui && pnpm install
	@echo "Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

## Show version information
version:
	@echo "Version: $(VERSION)"
	@echo "Build Time: $(BUILD_TIME)"
	@echo "Commit Hash: $(COMMIT_HASH)"

# UPX compression tool
UPX = $(shell which upx)

# Cross-platform compilation targets
$(PLATFORMS):
	@echo "Building for $(OS)/$(ARCH)..."
	cd . && \
	CGO_ENABLED=0 GOOS=$(OS) GOARCH=$(ARCH) go build \
		-ldflags "-X $(GO_MODULE)/internal/config.Version=$(VERSION) \
				  -X $(GO_MODULE)/internal/config.BuildTime=$(BUILD_TIME) \
				  -X $(GO_MODULE)/internal/config.Commit=$(COMMIT_HASH)" \
		-o dist/$(OS)-$(ARCH)/$(APP_NAME) cmd/server/main.go
ifneq ($(UPX),)
	@echo "Compressing binary with upx..."
	$(UPX) -9 dist/$(OS)-$(ARCH)/$(APP_NAME)
else
	@echo "Warning: upx not found, skipping compression"
endif

## Cross-platform compilation for all platforms
cross-build: $(PLATFORMS)

## Create release packages
release: cross-build
	@echo "Copying configuration files to release directories..."
	cp configs/* dist/linux-amd64/
	cp configs/* dist/linux-arm64/
	tar -czvf dist/$(APP_NAME)-$(VERSION)-linux-amd64.tar.gz -C dist/linux-amd64 $(APP_NAME) config.yaml
	tar -czvf dist/$(APP_NAME)-$(VERSION)-linux-arm64.tar.gz -C dist/linux-arm64 $(APP_NAME) config.yaml

## Count Go code lines
cloc:
	@echo "Counting Go code lines (sorted by line count):"
	@echo ""
	@echo "Lines | File"
	@echo "----- | ----"
	@find . -name "*.go" -type f \
		-not -path "./vendor/*" \
		-not -path "./docs/*" \
		-not -path "./ui/node_modules/*" \
		| while read file; do \
			lines=$$(wc -l < "$$file"); \
			echo "$$lines $$file"; \
		done \
		| sort -nr \
		| awk '{printf "%5d | %s\n", $$1, $$2}'

## Build Debian package
deb: build-server
	@echo "Building Debian package..."
	@mkdir -p dist/deb/DEBIAN
	@mkdir -p dist/deb/usr/local/bin
	@mkdir -p dist/deb/etc/$(APP_NAME)
	@mkdir -p dist/deb/var/log/$(APP_NAME)
	@mkdir -p dist/deb/usr/lib/systemd/system
	@mkdir -p dist/deb/usr/share/doc/$(APP_NAME)
	
	# Copy binary file
	cp bin/server dist/deb/usr/local/bin/$(APP_NAME)
	
	# Detect and use UPX compression
ifneq ($(UPX),)
	@echo "Compressing binary with upx..."
	$(UPX) -9 dist/deb/usr/local/bin/$(APP_NAME)
else
	@echo "Warning: upx not found, skipping compression"
endif
	
	# Copy configuration files
	cp configs/* dist/deb/etc/$(APP_NAME)/
	
	# Create control file
	@echo "Package: $(APP_NAME)" > dist/deb/DEBIAN/control
	@echo "Version: $(VERSION)" >> dist/deb/DEBIAN/control
	@echo "Section: utils" >> dist/deb/DEBIAN/control
	@echo "Priority: optional" >> dist/deb/DEBIAN/control
	@echo "Architecture: amd64" >> dist/deb/DEBIAN/control
	@echo "Maintainer: QueryWeb3 Team <team@queryweb3.com>" >> dist/deb/DEBIAN/control
	@echo "Description: QueryWeb3 Data Analysis Platform" >> dist/deb/DEBIAN/control
	@echo " Web3 data analysis platform providing volume statistics and yield data." >> dist/deb/DEBIAN/control
	
	# Create postinst script
	@echo "#!/bin/bash" > dist/deb/DEBIAN/postinst
	@echo "chmod +x /usr/local/bin/$(APP_NAME)" >> dist/deb/DEBIAN/postinst
	@echo "systemctl daemon-reload" >> dist/deb/DEBIAN/postinst
	@chmod +x dist/deb/DEBIAN/postinst
	
	# Create systemd service file
	@echo "[Unit]" > dist/deb/usr/lib/systemd/system/$(APP_NAME).service
	@echo "Description=QueryWeb3 Data Analysis Platform" >> dist/deb/usr/lib/systemd/system/$(APP_NAME).service
	@echo "After=network.target" >> dist/deb/usr/lib/systemd/system/$(APP_NAME).service
	@echo "" >> dist/deb/usr/lib/systemd/system/$(APP_NAME).service
	@echo "[Service]" >> dist/deb/usr/lib/systemd/system/$(APP_NAME).service
	@echo "Type=simple" >> dist/deb/usr/lib/systemd/system/$(APP_NAME).service
	@echo "User=root" >> dist/deb/usr/lib/systemd/system/$(APP_NAME).service
	@echo "ExecStart=/usr/local/bin/$(APP_NAME)" >> dist/deb/usr/lib/systemd/system/$(APP_NAME).service
	@echo "WorkingDirectory=/etc/$(APP_NAME)" >> dist/deb/usr/lib/systemd/system/$(APP_NAME).service
	@echo "Restart=always" >> dist/deb/usr/lib/systemd/system/$(APP_NAME).service
	@echo "RestartSec=5" >> dist/deb/usr/lib/systemd/system/$(APP_NAME).service
	@echo "Environment=QUERY_WEB3_CONFIG_PATH=/etc/$(APP_NAME)/config.yaml" >> dist/deb/usr/lib/systemd/system/$(APP_NAME).service
	@echo "" >> dist/deb/usr/lib/systemd/system/$(APP_NAME).service
	@echo "[Install]" >> dist/deb/usr/lib/systemd/system/$(APP_NAME).service
	@echo "WantedBy=multi-user.target" >> dist/deb/usr/lib/systemd/system/$(APP_NAME).service
	
	# Create copyright file
	@echo "QueryWeb3 Data Analysis Platform" > dist/deb/usr/share/doc/$(APP_NAME)/copyright
	@echo "Copyright $(shell date +%Y) QueryWeb3 Team" >> dist/deb/usr/share/doc/$(APP_NAME)/copyright
	
	# Build deb package
	dpkg-deb --build dist/deb dist/$(APP_NAME)_$(VERSION)_amd64.deb
	@echo "Debian package built: dist/$(APP_NAME)_$(VERSION)_amd64.deb"

## Build RPM package
rpm: build-server
	@echo "Building RPM package..."
	@mkdir -p dist/rpm/BUILD
	@mkdir -p dist/rpm/RPMS
	@mkdir -p dist/rpm/SOURCES
	@mkdir -p dist/rpm/SPECS
	@mkdir -p dist/rpm/SRPMS
	
	# Copy binary file to build directory
	cp bin/server dist/rpm/BUILD/$(APP_NAME)
	
	# Detect and use UPX compression
ifneq ($(UPX),)
	@echo "Compressing binary with upx..."
	$(UPX) -9 dist/rpm/BUILD/$(APP_NAME)
else
	@echo "Warning: upx not found, skipping compression"
endif
	
	# Copy configuration files
	mkdir -p dist/rpm/BUILD/etc/$(APP_NAME)
	cp configs/* dist/rpm/BUILD/etc/$(APP_NAME)/
	
	# Create spec file
	@echo "Name: $(APP_NAME)" > dist/rpm/SPECS/$(APP_NAME).spec
	@echo "Version: $(shell echo $(VERSION) | sed 's/^v//')" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "Release: 1" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "Summary: QueryWeb3 Data Analysis Platform" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "License: MIT" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "URL: https://github.com/query-web3/website" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "BuildArch: x86_64" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "%description" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "Web3 data analysis platform providing volume statistics and yield data." >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "%prep" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "%build" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "%install" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "mkdir -p %{buildroot}/usr/local/bin" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "mkdir -p %{buildroot}/etc/$(APP_NAME)" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "mkdir -p %{buildroot}/var/log/$(APP_NAME)" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "mkdir -p %{buildroot}/usr/lib/systemd/system" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "install -m 755 $(APP_NAME) %{buildroot}/usr/local/bin/" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "install -m 644 *.yaml %{buildroot}/etc/$(APP_NAME)/" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "%files" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "/usr/local/bin/$(APP_NAME)" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "/etc/$(APP_NAME)/*.yaml" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "/var/log/$(APP_NAME)" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "%post" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "systemctl daemon-reload" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "%preun" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "systemctl stop $(APP_NAME) || true" >> dist/rpm/SPECS/$(APP_NAME).spec
	@echo "systemctl disable $(APP_NAME) || true" >> dist/rpm/SPECS/$(APP_NAME).spec
	
	# Build RPM package
	rpmbuild -bb dist/rpm/SPECS/$(APP_NAME).spec --define "_topdir $(shell pwd)/dist/rpm"
	mv dist/rpm/RPMS/x86_64/$(APP_NAME)-*.rpm dist/
	@echo "RPM package built: dist/$(APP_NAME)-*.rpm"
