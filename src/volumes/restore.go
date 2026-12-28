// dtools2
// Written by J.F. Gratton <jean-francois@famillegratton.net>
// Original timestamp: 2026/10/18
// Original filename: src/volumes/restore.go

package volumes

import (
	"bufio"
	"compress/gzip"
	"dtools2/blacklist"
	"dtools2/rest"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"

	ce "github.com/jeanfrancoisgratton/customError/v3"
	hftx "github.com/jeanfrancoisgratton/helperFunctions/v5/terminalfx"
	"github.com/ulikunitz/xz"
)

// RestoreVolume uploads a tar(.gz|.xz|.txz) archive to /containers/{id}/archive (upload).
// The archive was created by BackupVolume with ?path=/data, so entries are rooted at "data/..."
// (e.g. "data/pg_data/..."). We PUT to ?path=/ so "data/" extracts to /data/ inside the volume,
// matching the original mount point exactly.
//
// Since 3.8.0, the archive starts with the volume configuration (see backup_metadata.go); it is
// stripped from the stream before the upload. A missing volume is created with that configuration.
// An existing volume is kept as-is, configuration included, and only its content is wiped: deleting
// it would lose that configuration, and would not even empty a volume backed by a bind mount or a
// network share, whose content survives the volume's deletion.
//
// Failure handling: until the volume is wiped or created, nothing has been altered and the stopped
// containers are restarted. From then on, the volume might be empty or partially restored, so the
// containers are left stopped rather than restarted on top of inconsistent data.
func RestoreVolume(client *rest.Client, volumeName, archivePath string) *ce.CustomError {
	archivePath = normalizeArchiveName(archivePath)

	if !rest.QuietOutput {
		fmt.Println(hftx.InProgressSign(fmt.Sprintf("Restoring %s from %s", hftx.Blue(volumeName), hftx.Blue(archivePath))))
		showTimeoutNotes()
	}

	// Blacklisting guards against bulk volume removal; a restore is not a data removal operation,
	// so a blacklisted volume only yields a warning
	if !rest.QuietOutput {
		if isBL, blerr := blacklist.IsResourceBlackListed("volumes", volumeName); blerr != nil {
			fmt.Println(hftx.WarningSign("Unable to check the volume blacklist: " + blerr.Error()))
		} else if isBL {
			fmt.Println(hftx.WarningSign(fmt.Sprintf("Volume %s is blacklisted; it is restored anyway", hftx.Yellow(volumeName))))
		}
	}

	// Fail early on an unreadable archive, before anything is stopped or wiped
	file, oerr := os.Open(archivePath)
	if oerr != nil {
		return fail("Unable to open archive", oerr.Error())
	}
	defer file.Close()

	stream, serr := decompressedReader(file, archivePath)
	if serr != nil {
		return serr
	}
	body := bufio.NewReader(stream)
	meta, merr := readMetadataEntry(body)
	if merr != nil {
		return merr
	}
	if !rest.QuietOutput {
		showArchivedConfig(meta)
	}

	if err := ensureImageExists(client, BackupImage); err != nil {
		return err
	}

	existing, exists, verr := getVolume(client, volumeName)
	if verr != nil {
		return verr
	}
	if exists && meta != nil && !rest.QuietOutput {
		if diffs := configDifferences(existing, meta.Volume); len(diffs) > 0 {
			warnConfigDifferences(volumeName, diffs)
		}
	}

	// Stop containers using the volume
	attachedContainers, err := getContainersUsingVolume(client, volumeName)
	if !rest.QuietOutput {
		showAttachedContainers(attachedContainers)
	}
	if err != nil {
		return err
	}
	if len(attachedContainers) > 0 {
		if !rest.QuietOutput {
			fmt.Println(hftx.InProgressSign(fmt.Sprintf("Stopping the %d container(s) attached to %s", len(attachedContainers), volumeName)))
		}
		if stopped, e := stopContainers(client, attachedContainers); e != nil {
			restartAfterFailure(client, stopped)
			return e
		}
	}

	if e := restoreFromArchive(client, volumeName, exists, meta, body); e != nil {
		warnLeftStopped(volumeName, attachedContainers)
		return e
	}

	return startContainers(client, attachedContainers)
}

// decompressedReader exposes the raw tar stream of the archive, decompressing it as its name says
func decompressedReader(file io.Reader, archivePath string) (io.Reader, *ce.CustomError) {
	switch {
	case isGzipArchive(archivePath):
		gr, gerr := gzip.NewReader(file)
		if gerr != nil {
			return nil, fail("Unable to create the gzip reader", gerr.Error())
		}
		return gr, nil
	case isXzArchive(archivePath):
		xzr, xerr := xz.NewReader(file)
		if xerr != nil {
			return nil, fail("Unable to create the xz reader", xerr.Error())
		}
		return xzr, nil
	}
	return file, nil
}

// restoreFromArchive empties the volume (or creates it), then uploads the archive through the temp container
func restoreFromArchive(client *rest.Client, volumeName string, exists bool, meta *archiveMetadata, body io.Reader) *ce.CustomError {
	if exists {
		if !rest.QuietOutput {
			fmt.Println(hftx.InProgressSign(fmt.Sprintf("Wiping the content of volume %s", hftx.Green(volumeName))))
		}
		if e := wipeVolume(client, volumeName, BackupImage); e != nil {
			return e
		}
	} else if e := createRestoredVolume(client, volumeName, meta); e != nil {
		return e
	}

	// Create & start temp container
	containerID, cerr := startTempContainer(client, BackupImage, volumeName)
	if cerr != nil {
		return cerr
	}

	if e := uploadArchive(client, containerID, body); e != nil {
		cleanupTempContainer(client, containerID)
		return e
	}

	if !NoCleanup {
		if e := stopAndRemoveContainer(client, containerID); e != nil {
			return e
		}
	}
	return nil
}

// uploadArchive PUTs the tar stream (metadata entry already stripped) into the temp container
func uploadArchive(client *rest.Client, containerID string, body io.Reader) *ce.CustomError {
	// PUT to path=/ so "data/" entries from the archive land at /data/ inside the volume.
	q := url.Values{}
	q.Set("path", "/")

	headers := http.Header{}
	headers.Set("Content-Type", "application/x-tar")

	resp, derr := client.Do(rest.Context, http.MethodPut, "/containers/"+containerID+"/archive", q, body, headers)
	if derr != nil {
		return fail("Unable to perform the restore http request", derr.Error())
	}
	defer resp.Body.Close()

	if serr := checkStatus(resp, http.StatusOK, http.StatusNoContent); serr != nil {
		return fail("Restore failed", serr.Error())
	}
	return nil
}
