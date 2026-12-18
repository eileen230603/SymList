VERSION ?= 1.0.0
GO_BUILD = go build -trimpath -buildvcs=false
.PHONY: build run frontend windows-amd64 macos-arm64 macos-amd64 deb-amd64 deb-arm64

build: frontend
	cd backend && $(GO_BUILD) -o ../dist/symlist$(shell cd backend && go env GOEXE) .

run: build
	./dist/symlist$(shell cd backend && go env GOEXE)

frontend: frontend/node_modules/.symlist-installed
	cd frontend && npm run build
	node -e "const fs=require('node:fs'), d='backend/frontend/dist'; fs.rmSync(d,{recursive:true,force:true}); fs.cpSync('frontend/dist',d,{recursive:true}); fs.writeFileSync(d+'/.gitkeep','')"

frontend/node_modules/.symlist-installed: frontend/package.json frontend/package-lock.json
	cd frontend && npm ci
	touch $@

windows-amd64: frontend
	cd backend && CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO_BUILD) -o ../dist/symlist-$@.exe .

macos-arm64 macos-amd64: macos-%: frontend
	cd backend && CGO_ENABLED=0 GOOS=darwin GOARCH=$* $(GO_BUILD) -o ../dist/symlist-$@ .

deb-amd64 deb-arm64: deb-%: frontend
	mkdir -p dist/$@/DEBIAN dist/$@/usr/bin
	cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=$* $(GO_BUILD) -o ../dist/$@/usr/bin/symlist .
	printf '%s\n' 'Package: symlist' 'Version: $(VERSION)' 'Architecture: $*' 'Maintainer: SymList' 'Depends: dcmtk' 'Description: SymList DICOM Modality Worklist' > dist/$@/DEBIAN/control
	dpkg-deb --root-owner-group --build dist/$@ dist/symlist_$(VERSION)_$*.deb
