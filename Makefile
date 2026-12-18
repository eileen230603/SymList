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
.PHONY: build-packages
build-packages:
	cd frontend && npm run build
	node -e "const fs=require('node:fs'), d='backend/frontend/dist'; fs.rmSync(d,{recursive:true,force:true}); fs.cpSync('frontend/dist',d,{recursive:true}); fs.writeFileSync(d+'/.gitkeep','')"
	mkdir -p dist/linux/deb-amd64 dist/linux/deb-arm64 dist/mac/universal dist/mac/legacy dist/windows
	(cd backend && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -buildvcs=false -o ../dist/linux/symlist-amd64 .)
	(cd backend && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -buildvcs=false -o ../dist/linux/symlist-arm64 .)
	(cd backend && GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -buildvcs=false -o ../dist/mac/symlist-arm64 .)
	(cd backend && GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -buildvcs=false -o ../dist/mac/symlist-amd64 .)
	@if command -v lipo >/dev/null 2>&1; then \
		lipo -create -output dist/mac/universal/symlist dist/mac/symlist-arm64 dist/mac/symlist-amd64; \
	else \
		cp dist/mac/symlist-arm64 dist/mac/universal/symlist; \
	fi
	cp dist/mac/symlist-amd64 dist/mac/legacy/symlist
	(cd backend && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -buildvcs=false -o ../dist/windows/symlist.exe .)
	@if command -v dpkg-deb >/dev/null 2>&1; then \
		for arch in amd64 arm64; do \
			pkgdir="dist/linux/deb-$$arch/pkg"; \
			rm -rf "$$pkgdir"; \
			mkdir -p "$$pkgdir/DEBIAN" "$$pkgdir/usr/bin"; \
			cp "dist/linux/symlist-$$arch" "$$pkgdir/usr/bin/symlist"; \
			chmod 755 "$$pkgdir/usr/bin/symlist"; \
			printf "Package: symlist\nVersion: 1.0.0\nSection: utils\nPriority: optional\nArchitecture: %s\nMaintainer: MedicareSoft\nDepends: dcmtk\nDescription: SymList DICOM Modality Worklist\n" "$$arch" > "$$pkgdir/DEBIAN/control"; \
			dpkg-deb --build --root-owner-group "$$pkgdir" "dist/linux/deb-$$arch/symlist_1.0.0_$$arch.deb"; \
		done; \
	else \
		echo "dpkg-deb no instalado: deja los binarios listos o arma los .deb en CI/Debian"; \
	fi
