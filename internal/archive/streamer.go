package archive

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type FileHandler func(ctx context.Context, filename string, r io.Reader) error

func Stream(ctx context.Context, path string, handler FileHandler) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed opening file %s: %w", path, err)
	}
	defer file.Close()

	// Fast path for top level ZIP to avoid reading the whole file into RAM
	// ZIP requires random access (io.ReaderAt), which os.File provides efficiently
	if strings.EqualFold(filepath.Ext(path), ".zip") {
		return processZipFile(ctx, path, handler)
	}

	return processNode(ctx, filepath.Base(path), file, handler)
}

// processNode recursively unwraps streams by checking their magic bytes and extensions
func processNode(ctx context.Context, name string, r io.Reader, handler FileHandler) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	// Peek at the first 512 bytes without consuming them from the stream
	br := bufio.NewReader(r)
	magic, err := br.Peek(512)
	if err != nil && err != io.EOF {
		return fmt.Errorf("failed to read stream %s: %w", name, err)
	}

	// Detect gzip (magic bytes `0x1F 0x8B``)
	if len(magic) >= 2 && magic[0] == 0x1f && magic[1] == 0x8b {
		return processGzip(ctx, name, br, handler)
	}

	// Detect zip by (magic bytes `PK\x03\x04`)
	if len(magic) >= 4 && magic[0] == 'P' && magic[1] == 'K' && magic[2] == 0x03 && magic[3] == 0x04 {
		return processZipStream(ctx, name, br, handler)
	}

	// Detect tar. Tar files don't have a simple magic number at byte 0
	// They usually have 'ustar' at byte 257.
	isTar := false
	if len(magic) >= 262 {
		if string(magic[257:262]) == "ustar" {
			isTar = true
		}
	}
	ext := strings.ToLower(filepath.Ext(name))
	if isTar || ext == ".tar" {
		return processTar(ctx, name, br, handler)
	}

	// If nothing above returned, then it's a plaintext file (json, jsonl, xml, csv, txt, etc.)
	leafExt := strings.ToLower(filepath.Ext(name))

	// Check the extension
	// DataCite metadata can have .csv files, so it's better to check the file extension (so it's json)
	// Needs fixing, something like `func checkIfJson(r io.reader) bool` will do better than just the file extension check
	if leafExt != ".json" && leafExt != ".jsonl" {
		return nil
	}

	// Pass the buffered reader (br) to the handler so the peeked bytes aren't lost
	return handler(ctx, name, br)
}

func processGzip(ctx context.Context, name string, r io.Reader, handler FileHandler) error {
	gzr, err := gzip.NewReader(r)
	if err != nil {
		return fmt.Errorf("failed to create gzip reader for %s: %w", name, err)
	}
	defer gzr.Close()

	// Strip .gz to reveal the underlying file type (e.g., file.tar.gz -> file.tar)
	newName := name
	if strings.HasSuffix(strings.ToLower(name), ".gz") {
		newName = name[:len(name)-3]
	}

	// Recurse
	return processNode(ctx, newName, gzr, handler)
}

func processTar(ctx context.Context, name string, r io.Reader, handler FileHandler) error {
	tr := tar.NewReader(r)

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("failed reading tar header in %s: %w", name, err)
		}

		// Skip directories, symlinks, etc.
		if header.Typeflag != tar.TypeReg {
			continue
		}

		// Recurse into the tar entry
		if err := processNode(ctx, header.Name, tr, handler); err != nil {
			return fmt.Errorf("handler failed on %s: %w", header.Name, err)
		}
	}

	return nil
}

// processZipFile handles top level ZIPs
func processZipFile(ctx context.Context, path string, handler FileHandler) error {
	r, err := zip.OpenReader(path)
	if err != nil {
		return fmt.Errorf("failed opening zip %s: %w", path, err)
	}
	defer r.Close()

	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}

		err := func() error {
			rc, err := f.Open()
			if err != nil {
				return fmt.Errorf("failed opening zip entry %s: %w", f.Name, err)
			}
			defer rc.Close()

			// Recurse!
			return processNode(ctx, f.Name, rc, handler)
		}()
		if err != nil {
			return err
		}
	}
	return nil
}

// processZipStream handles ZIP files found inside other archives (e.g., a zip inside a tar)
// Note: standard library ZIP requires an io.ReaderAt, so it's required to load the inner ZIP into memory
func processZipStream(ctx context.Context, name string, r io.Reader, handler FileHandler) error {
	b, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("failed to buffer inner zip %s into memory: %w", name, err)
	}

	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return fmt.Errorf("failed to read inner zip stream %s: %w", name, err)
	}

	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}

		err := func() error {
			rc, err := f.Open()
			if err != nil {
				return fmt.Errorf("failed opening inner zip entry %s: %w", f.Name, err)
			}
			defer rc.Close()

			// Recurse
			return processNode(ctx, f.Name, rc, handler)
		}()
		if err != nil {
			return err
		}
	}
	return nil
}
