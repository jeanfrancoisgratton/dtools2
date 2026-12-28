// dtools2
// Written by J.F. Gratton <jean-francois@famillegratton.net>
// Original timestamp: 2026/12/27
// Original filename: src/volumes/backup_metadata.go

// Volume configuration (driver, driver options, labels) saved in backup archives, and used by
// restore to re-create a missing volume as it was

package volumes

import (
	"archive/tar"
	"bufio"
	"bytes"
	"dtools2/rest"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"strings"
	"time"

	ce "github.com/jeanfrancoisgratton/customError/v3"
	hftx "github.com/jeanfrancoisgratton/helperFunctions/v5/terminalfx"
)

// metadataEntryName is the archive entry holding the volume configuration. It sits at the archive
// root, next to "data/": a dtools release that predates it extracts it in the temp container's
// root filesystem, never in the volume, so newer archives remain restorable by older releases.
const metadataEntryName = ".dtools-volume.json"

const (
	metadataFormat  = 1
	maxMetadataSize = 1 << 20 // the entry is a few hundred bytes; anything that large is not ours
	tarBlockSize    = 512
)

// anonymousVolumeLabel marks the volumes the daemon created implicitly. `volume prune` removes those
// by default, so the label is never carried over to a restored volume.
const anonymousVolumeLabel = "com.docker.volume.anonymous"

// archiveMetadata is the content of the metadataEntryName entry
type archiveMetadata struct {
	Format   int          `json:"format"`
	BackupAt string       `json:"backupAt"`
	Volume   volumeConfig `json:"volume"`
}

// volumeConfig is what is needed to re-create a volume as it was when backed up
type volumeConfig struct {
	Name    string            `json:"name"`
	Driver  string            `json:"driver"`
	Options map[string]string `json:"options,omitempty"`
	Labels  map[string]string `json:"labels,omitempty"`
}

// getVolume inspects a volume without printing anything; found is false if it does not exist
func getVolume(client *rest.Client, name string) (vol Volume, found bool, err *ce.CustomError) {
	title := fmt.Sprintf("Error inspecting the volume %s", name)
	resp, derr := client.Do(rest.Context, http.MethodGet, "/volumes/"+name, nil, nil, nil)
	if derr != nil {
		return Volume{}, false, fail(title, derr.Error())
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		_, _ = io.Copy(io.Discard, resp.Body)
		return Volume{}, false, nil
	default:
		return Volume{}, false, fail(title, checkStatus(resp, http.StatusOK).Error())
	}
	if derr := json.NewDecoder(resp.Body).Decode(&vol); derr != nil {
		return Volume{}, false, fail(title, derr.Error())
	}
	return vol, true, nil
}

// writeMetadataEntry writes the volume configuration as the archive's first entry. The tar footer
// is deliberately not written: the daemon's own tar stream follows, footer included.
func writeMetadataEntry(w io.Writer, vol Volume) error {
	now := time.Now().UTC().Truncate(time.Second)
	body, err := json.MarshalIndent(archiveMetadata{
		Format:   metadataFormat,
		BackupAt: now.Format(time.RFC3339),
		Volume:   volumeConfig{Name: vol.Name, Driver: vol.Driver, Options: vol.Options, Labels: vol.Labels},
	}, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')

	tw := tar.NewWriter(w)
	hdr := &tar.Header{
		Typeflag: tar.TypeReg,
		Name:     metadataEntryName,
		Mode:     0o644,
		Size:     int64(len(body)),
		ModTime:  now,
		Format:   tar.FormatUSTAR, // a single header block, which is what readMetadataEntry expects
	}
	if err := tw.WriteHeader(hdr); err != nil {
		return err
	}
	if _, err := tw.Write(body); err != nil {
		return err
	}
	return tw.Flush() // pads the entry to a block boundary, without the end-of-archive footer
}

// readMetadataEntry consumes the metadata entry at the head of the archive's tar stream, if any.
// Archives made before it existed start directly with "data/": nil is then returned, and nothing is
// consumed. Either way, what is left in br is the daemon's tar stream, ready to be uploaded.
func readMetadataEntry(br *bufio.Reader) (*archiveMetadata, *ce.CustomError) {
	block, err := br.Peek(tarBlockSize)
	if len(block) < tarBlockSize {
		msg := "the archive is too short to be a tar archive" // even an empty one is 2 blocks long
		if err != nil && err != io.EOF {
			msg = err.Error()
		}
		return nil, fail("Unable to read the archive", msg)
	}
	// Only the name field is looked at: in an older archive, the first entry might be preceded by
	// a PAX header spanning more than the single block peeked at
	if name, _, _ := bytes.Cut(block[:100], []byte{0}); string(name) != metadataEntryName {
		return nil, nil
	}

	title := "Unable to read the archive metadata"
	hdr, herr := tar.NewReader(bytes.NewReader(block)).Next()
	if herr != nil {
		return nil, fail(title, herr.Error())
	}
	if hdr.Size > maxMetadataSize {
		return nil, fail(title, fmt.Sprintf("%s is %d bytes long, which cannot be right", metadataEntryName, hdr.Size))
	}
	if _, err := br.Discard(tarBlockSize); err != nil {
		return nil, fail(title, err.Error())
	}
	body := make([]byte, hdr.Size)
	if _, err := io.ReadFull(br, body); err != nil {
		return nil, fail(title, err.Error())
	}
	if pad := (tarBlockSize - hdr.Size%tarBlockSize) % tarBlockSize; pad > 0 {
		if _, err := br.Discard(int(pad)); err != nil {
			return nil, fail(title, err.Error())
		}
	}

	var meta archiveMetadata
	if err := json.Unmarshal(body, &meta); err != nil {
		return nil, fail(title, err.Error())
	}
	return &meta, nil
}

// restorableLabels returns the labels to give a restored volume: all of them, except the anonymous
// volume marker
func restorableLabels(labels map[string]string) map[string]string {
	out := maps.Clone(labels)
	delete(out, anonymousVolumeLabel)
	if len(out) == 0 {
		return nil
	}
	return out
}

// configDifferences lists what differs between an existing volume and the archived configuration
func configDifferences(vol Volume, cfg volumeConfig) []string {
	var diffs []string
	if cfg.Driver != "" && vol.Driver != cfg.Driver {
		diffs = append(diffs, fmt.Sprintf("driver (%s, archived: %s)", vol.Driver, cfg.Driver))
	}
	if !maps.Equal(vol.Options, cfg.Options) {
		diffs = append(diffs, "driver options")
	}
	if !maps.Equal(restorableLabels(vol.Labels), restorableLabels(cfg.Labels)) {
		diffs = append(diffs, "labels")
	}
	return diffs
}

// createRestoredVolume creates the missing volume restore targets, with the archived driver, driver
// options and labels. An archive without metadata (made before 3.8.0) gives the daemon defaults.
func createRestoredVolume(client *rest.Client, volumeName string, meta *archiveMetadata) *ce.CustomError {
	title := fmt.Sprintf("Error creating the volume %s", volumeName)
	opts := VolumeCreateOptions{Name: volumeName}
	if meta != nil {
		opts.Driver = meta.Volume.Driver
		opts.DriverOpts = meta.Volume.Options
		opts.Labels = restorableLabels(meta.Volume.Labels)
	}
	if !rest.QuietOutput {
		driver := opts.Driver
		if driver == "" {
			driver = "daemon default"
		}
		fmt.Println(hftx.InProgressSign(fmt.Sprintf("Creating volume %s (driver: %s, %d driver option(s), %d label(s))",
			hftx.Green(volumeName), driver, len(opts.DriverOpts), len(opts.Labels))))
		if meta != nil && len(opts.Labels) != len(meta.Volume.Labels) {
			fmt.Println(hftx.InfoSign(fmt.Sprintf("The %s label is not carried over: it would make the volume prunable as an anonymous one",
				anonymousVolumeLabel)))
		}
	}

	buf, jerr := json.Marshal(opts)
	if jerr != nil {
		return fail(title, jerr.Error())
	}
	headers := http.Header{}
	headers.Set("Content-Type", "application/json")

	resp, err := client.Do(rest.Context, http.MethodPost, "/volumes/create", nil, bytes.NewReader(buf), headers)
	if err != nil {
		return fail(title, err.Error())
	}
	defer resp.Body.Close()
	if serr := checkStatus(resp, http.StatusCreated); serr != nil {
		return fail(title, serr.Error())
	}
	return nil
}

// showArchivedConfig describes the volume configuration carried by the archive
func showArchivedConfig(meta *archiveMetadata) {
	if meta == nil {
		fmt.Println(hftx.InfoSign("The archive carries no volume configuration (made before dtools 3.8.0): " +
			"a missing volume gets created with the daemon defaults"))
		return
	}
	fmt.Println(hftx.InfoSign(fmt.Sprintf("Archived volume: %s, backed up %s (driver: %s, %d driver option(s), %d label(s))",
		hftx.Blue(meta.Volume.Name), meta.BackupAt, meta.Volume.Driver, len(meta.Volume.Options), len(meta.Volume.Labels))))
}

// warnConfigDifferences tells the user that an existing volume is kept as-is although it is
// configured differently from the archived one
func warnConfigDifferences(volumeName string, diffs []string) {
	fmt.Println(hftx.WarningSign(fmt.Sprintf("Volume %s already exists with different %s than the archived volume; "+
		"its current configuration is kept. Remove the volume beforehand to have it re-created as archived",
		hftx.Yellow(volumeName), strings.Join(diffs, ", "))))
}
