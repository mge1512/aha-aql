# generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd

BINARY      := mcp-server-aha-aql
VERSION     := 0.25.0
SPEC_SHA256 := 3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd
LLM_NAME    := claude-opus-5-5

PREFIX  ?= /usr
BINDIR  ?= $(PREFIX)/bin
MANDIR  ?= $(PREFIX)/share/man
UNITDIR ?= $(PREFIX)/lib/systemd/system
DESTDIR ?=

LIBAQL_DIR     = vendor/github.com/mge1512/aql/go/aql
LIBAQL_VERSION = 0.8.0
LIBAQL_SHA256  = 5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638

LDFLAGS := -X main.serverVersion=$(VERSION)

.PHONY: all build test install clean man check-libaql vendor-tarball

all: build

# vendor/ is a directory, not a phony target. This rule runs when vendor/
# is missing or older than go.mod or go.sum.
vendor: go.mod go.sum
	go mod vendor
	touch vendor

check-libaql: vendor
	@test "$$(cat $(LIBAQL_DIR)/VERSION)" = "$(LIBAQL_VERSION)" || \
	  { echo "check-libaql: libaql $(LIBAQL_VERSION) is needed" >&2; exit 1; }
	@grep -qx 'SPEC_SHA256 = $(LIBAQL_SHA256)' $(LIBAQL_DIR)/Makefile || \
	  { echo "check-libaql: the specification of libaql has another hash" >&2; exit 1; }

build: vendor check-libaql
	CGO_ENABLED=0 go build -mod=vendor -ldflags="$(LDFLAGS)" -o $(BINARY) .

test: vendor check-libaql
	CGO_ENABLED=0 go test -mod=vendor -count=1 -timeout 20m ./independent_tests/$(LLM_NAME)/...

man: $(BINARY).1

$(BINARY).1: $(BINARY).1.md
	pandoc $(BINARY).1.md -s -t man -o $(BINARY).1

install: build man
	install -D -m 0755 $(BINARY) $(DESTDIR)$(BINDIR)/$(BINARY)
	install -D -m 0644 $(BINARY).1 $(DESTDIR)$(MANDIR)/man1/$(BINARY).1
	install -D -m 0644 $(BINARY).service $(DESTDIR)$(UNITDIR)/$(BINARY).service

# Generate the vendor tarball for OBS/RPM and DEB builds; run once per release.
vendor-tarball: vendor check-libaql
	tar -cJf $(BINARY)-$(VERSION)-vendor.tar.xz vendor/

clean:
	rm -rf $(BINARY) vendor $(BINARY)-*-vendor.tar.xz
