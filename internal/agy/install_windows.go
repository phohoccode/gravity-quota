package agy

import (
	"bytes"
	"context"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"golang.org/x/sys/windows"
)

// This is the release manifest used by Google's Windows Antigravity CLI installer.
const releaseManifests = "https://antigravity-cli-auto-updater-974169037036.us-central1.run.app/manifests/"
const releaseAssetHost = "storage.googleapis.com"

type release struct {
	Version string `json:"version"`
	URL     string `json:"url"`
	SHA512  string `json:"sha512"`
}

func Install(ctx context.Context) error {
	destination := officialPath()
	if destination == "" || (runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64") {
		return errors.New("the Antigravity CLI requires a Windows x64 or ARM64 user profile")
	}
	if client, err := Open(destination); err == nil {
		_, err := client.Version(ctx)
		return err
	}

	httpClient := &http.Client{CheckRedirect: func(req *http.Request, previous []*http.Request) error {
		if !trustedReleaseURL(req.URL.String()) || len(previous) >= 10 {
			return errors.New("the Antigravity download redirected to an invalid address")
		}
		return nil
	}}
	manifestBody, err := releaseDownload(ctx, httpClient, releaseManifests+"windows_"+runtime.GOARCH+".json")
	if err != nil {
		return fmt.Errorf("could not reach Google's Antigravity release service: %w", err)
	}
	var manifest release
	body, readErr := io.ReadAll(io.LimitReader(manifestBody, 64<<10))
	_ = manifestBody.Close()
	if readErr != nil || json.Unmarshal(body, &manifest) != nil || manifest.Version == "" {
		return errors.New("the Google release service returned an unreadable Antigravity release manifest")
	}
	digest, err := hex.DecodeString(manifest.SHA512)
	if err != nil || len(digest) != sha512.Size {
		return errors.New("the Antigravity release manifest has an invalid checksum")
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0700); err != nil {
		return fmt.Errorf("create the Antigravity installation folder: %w", err)
	}
	artifact, err := releaseDownload(ctx, httpClient, manifest.URL)
	if err != nil {
		return fmt.Errorf("download Antigravity from Google: %w", err)
	}
	defer artifact.Close()
	staged, err := os.CreateTemp(filepath.Dir(destination), ".gq-agy-*.exe")
	if err != nil {
		return fmt.Errorf("prepare the Antigravity download: %w", err)
	}
	defer os.Remove(staged.Name())
	hash := sha512.New()
	const maxDownload = 1 << 30
	size, copyErr := io.Copy(io.MultiWriter(staged, hash), io.LimitReader(artifact, maxDownload+1))
	if copyErr == nil {
		copyErr = staged.Sync()
	}
	if err := errors.Join(copyErr, staged.Close()); err != nil {
		return fmt.Errorf("save the Antigravity download: %w", err)
	}
	if size > maxDownload || !bytes.Equal(hash.Sum(nil), digest) {
		return errors.New("the Antigravity download did not match Google's checksum")
	}
	version, err := (Client{path: staged.Name()}).Version(ctx)
	if err != nil || version != manifest.Version {
		return errors.New("the verified download did not run as the expected Antigravity version")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	from, _ := windows.UTF16PtrFromString(staged.Name())
	to, _ := windows.UTF16PtrFromString(destination)
	if err := windows.MoveFileEx(from, to, windows.MOVEFILE_WRITE_THROUGH); err != nil {
		// A parallel launch may have installed it while this download was running.
		if client, openErr := Open(destination); openErr == nil {
			if _, versionErr := client.Version(ctx); versionErr == nil {
				return nil
			}
		}
		return fmt.Errorf("place Antigravity in its installation folder: %w", err)
	}
	return nil
}

func releaseDownload(ctx context.Context, client *http.Client, address string) (io.ReadCloser, error) {
	if !trustedReleaseURL(address) {
		return nil, errors.New("the Antigravity release URL is invalid")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil || !trustedReleaseURL(request.URL.String()) {
		return nil, errors.New("the Antigravity release URL is invalid")
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		_ = response.Body.Close()
		return nil, fmt.Errorf("the Google release service returned HTTP %d", response.StatusCode)
	}
	return response.Body, nil
}

func trustedReleaseURL(address string) bool {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" || u.User != nil || !strings.EqualFold(u.Hostname(), releaseAssetHost) {
		return false
	}
	return u.Port() == "" || u.Port() == "443"
}
