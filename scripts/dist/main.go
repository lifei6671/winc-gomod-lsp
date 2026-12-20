// Command dist creates local distribution archives. It never publishes them.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"debug/buildinfo"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/lsp"
	"golang.org/x/mod/semver"
)

const version = "v" + lsp.Version

type target struct{ os, arch string }

func (t target) binary() string {
	if t.os == "windows" {
		return "gomod-lsp.exe"
	}
	return "gomod-lsp"
}

func main() {
	out := flag.String("out", "dist/p5", "new output directory")
	pluginOnly := flag.Bool("plugin-only", false, "package only the Winc plugin and its checksum")
	tag := flag.String("tag", "", "tested release tag (omit for local preview)")
	flag.Parse()
	if flag.NArg() != 0 {
		log.Fatal("unexpected argument")
	}
	if err := run(*out, *tag, *pluginOnly); err != nil {
		log.Fatal(err)
	}
}

func run(out, tag string, pluginOnly bool) error {
	if tag != "" {
		if tag != version || semver.Canonical(tag) != tag || semver.Prerelease(tag) != "" {
			return fmt.Errorf("expected release tag %s", version)
		}
		status, err := exec.Command("git", "status", "--porcelain").Output()
		if err != nil || len(status) != 0 {
			return fmt.Errorf("tag builds require a clean Git working tree")
		}
		tags, err := exec.Command("git", "tag", "--points-at", "HEAD").Output()
		if err != nil || !slices.Contains(strings.Fields(string(tags)), tag) {
			return fmt.Errorf("HEAD must be tagged %s", tag)
		}
	}
	plugin, err := pluginFiles("plugins/winc")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0755); err != nil {
		return err
	}
	if _, err := os.Lstat(out); !os.IsNotExist(err) {
		return fmt.Errorf("choose a new output directory: %s", out)
	}
	stage, err := os.MkdirTemp(filepath.Dir(out), ".dist-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	var sums bytes.Buffer
	if err := archive(stage, pluginID+"-"+lsp.Version+".zip", plugin, "", &sums); err != nil {
		return err
	}
	if !pluginOnly {
		docs, err := serverDocs()
		if err != nil {
			return err
		}
		for _, goos := range []string{"windows", "darwin", "linux"} {
			for _, arch := range []string{"amd64", "arm64"} {
				t := target{goos, arch}
				if err := serverArchive(stage, t, docs, &sums); err != nil {
					return err
				}
			}
		}
	}
	if err := os.WriteFile(filepath.Join(stage, "SHA256SUMS"), sums.Bytes(), 0644); err != nil {
		return err
	}
	// On Windows a newly written ZIP can briefly be open without delete sharing.
	// Retry only the final directory rename, never rebuild or replace an output.
	for attempt := 0; ; attempt++ {
		err := os.Rename(stage, out)
		if err == nil {
			break
		}
		if runtime.GOOS != "windows" || !errors.Is(err, fs.ErrPermission) || attempt == 3 {
			return err
		}
		time.Sleep(50 * time.Millisecond << attempt)
		if _, statErr := os.Lstat(out); !errors.Is(statErr, fs.ErrNotExist) {
			return err
		}
	}
	fmt.Print(sums.String())
	return nil
}

func serverDocs() (map[string][]byte, error) {
	files := map[string][]byte{"VERSION": []byte(version + "\n")}
	for _, name := range []string{"LICENSE", "CHANGELOG.md", "INSTALL.md", "docs/evidence/installation/market-dev-0.1.1.jpg"} {
		b, err := os.ReadFile(name)
		if err != nil {
			return nil, err
		}
		files[name] = b
	}
	var licenses bytes.Buffer
	for _, pkg := range []string{"runtime", "github.com/sourcegraph/jsonrpc2", "golang.org/x/mod/modfile"} {
		dir, err := exec.Command("go", "list", "-mod=readonly", "-f", "{{if .Standard}}{{.Root}}{{else}}{{.Module.Dir}}{{end}}", pkg).Output()
		if err != nil {
			return nil, fmt.Errorf("locate %s: %w", pkg, err)
		}
		data, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(dir)), "LICENSE"))
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(&licenses, "%s\n\n%s\n", pkg, data)
	}
	files["THIRD_PARTY_LICENSES.txt"] = licenses.Bytes()
	return files, nil
}

func serverArchive(dir string, t target, docs map[string][]byte, sums *bytes.Buffer) error {
	path := filepath.Join(dir, t.binary())
	cmd := exec.Command("go", "build", "-mod=readonly", "-trimpath", "-buildvcs=false", "-ldflags=-s -w", "-o", path, "./cmd/gomod-lsp")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+t.os, "GOARCH="+t.arch)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("build %s/%s: %w", t.os, t.arch, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil {
		return err
	}
	if err := checkBinary(data, t); err != nil {
		return err
	}
	files := maps.Clone(docs)
	files[t.binary()] = data
	name := fmt.Sprintf("gomod-lsp-%s-%s-%s.zip", version, t.os, t.arch)
	return archive(dir, name, files, t.binary(), sums)
}

func checkBinary(data []byte, t target) error {
	info, err := buildinfo.Read(bytes.NewReader(data))
	if err != nil {
		return err
	}
	settings := map[string]string{}
	for _, setting := range info.Settings {
		settings[setting.Key] = setting.Value
	}
	if info.Path != "github.com/lifei6671/winc-gomod-lsp/cmd/gomod-lsp" ||
		settings["GOOS"] != t.os || settings["GOARCH"] != t.arch || settings["CGO_ENABLED"] != "0" {
		return fmt.Errorf("unexpected build metadata for %s/%s", t.os, t.arch)
	}
	return nil
}

func archive(dir, name string, files map[string][]byte, executable string, sums *bytes.Buffer) error {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, file := range slices.Sorted(maps.Keys(files)) {
		mode := fs.FileMode(0644)
		if file == executable {
			mode = 0755
		}
		h := zip.FileHeader{Name: file, Method: zip.Deflate, ModifiedDate: 33} // 1980-01-01
		h.SetMode(mode)
		entry, err := w.CreateHeader(&h)
		if err != nil {
			return err
		}
		if _, err := entry.Write(files[file]); err != nil {
			return err
		}
	}
	if err := w.Close(); err != nil {
		return err
	}
	fmt.Fprintf(sums, "%x  %s\n", sha256.Sum256(buf.Bytes()), name)
	return os.WriteFile(filepath.Join(dir, name), buf.Bytes(), 0644)
}
