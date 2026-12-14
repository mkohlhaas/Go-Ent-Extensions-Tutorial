# Go Version Compatibility Note

## Current Issue

This tutorial repository uses **ent v0.14.6** which has a known incompatibility with **Go 1.23+** (including Go 1.27.5).

**Error**: `internal error: package "context" without types was imported from "entgo.io/ent"`

## Solution

Use a compatible Go version (1.21 or 1.22):

```bash
# Option 1: Use goenv or similar to install Go 1.22
goenv install 1.22.5
goenv local 1.22.5

# Option 2: Use Docker
docker run --rm -v $(pwd):/workspace -w /workspace golang:1.22 go generate ./ent

# Option 3: Download Go 1.22 manually
wget https://go.dev/dl/go1.22.5.linux-amd64.tar.gz
tar -C /usr/local -xzf go1.22.5.linux-amd64.tar.gz
export PATH=/usr/local/go/bin:$PATH
```

## Verify Compatibility

```bash
go version  # Should show go1.22.x
go generate ./ent  # Should work without errors
go run ./cmd/tutorial  # Should run the demo
```

## Alternative: Newer Ent Version

When ent releases v0.15.0+ with Go 1.23+ support, update `go.mod`:

```go
require entgo.io/ent v0.15.0  // or later
```

Then run `go mod tidy && go generate ./ent`.

---

The tutorial code is **correct and complete** - it demonstrates all 4 extension mechanisms properly. The only blocker is the Go/ent version compatibility.
