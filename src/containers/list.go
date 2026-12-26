// containers/list.go
// dtools2
// Written by J.F. Gratton <jean-francois@famillegratton.net>
// Original timestamp: 2025/11/24 20:29
// Original filename: src/containers/list.go

package containers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"

	"dtools2/extras"
	"dtools2/rest"

	ce "github.com/jeanfrancoisgratton/customError/v3"
	hfjson "github.com/jeanfrancoisgratton/helperFunctions/v5/prettyjson"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
)

func ListContainers(client *rest.Client, outputDisplay bool) ([]ContainerSummary, *ce.CustomError) {
	q := url.Values{}
	if OnlyRunningContainers {
		q.Set("all", "false")
	} else {
		q.Set("all", "true")
	}

	if DisplaySizeValues {
		q.Set("size", "true")
	} else {
		q.Set("size", "false")
	}

	resp, err := client.Do(rest.Context, http.MethodGet, "/containers/json", q, nil, nil)
	if err != nil {
		return nil, &ce.CustomError{Title: "Unable to list containers", Message: err.Error()}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, &ce.CustomError{Title: "http request returned an error", Message: "GET /containers/json returned " + resp.Status}
	}

	var containers []ContainerSummary
	if err := json.NewDecoder(resp.Body).Decode(&containers); err != nil {
		return nil,
			&ce.CustomError{Title: "Unable to decode JSON", Message: err.Error()}
	}

	// If we're not supposed to display anything, return data only.
	if !outputDisplay {
		return containers, nil
	}

	// Optional: write JSON payload to a file and/or render JSON to stdout.
	// This is only done when outputDisplay is true (i.e., list commands).
	var payloadBytes []byte
	if extras.OutputFile != "" {
		b, cerr := extras.Send2File(containers, extras.OutputFile)
		if cerr != nil {
			return nil, cerr
		}
		payloadBytes = b
	}

	// --format takes precedence over --json, tables and ignores --quiet.
	if extras.OutputFormat != "" {
		rows, cerr := extras.ExtractFormatRows(containers, extras.OutputFormat)
		if cerr != nil {
			return nil, cerr
		}
		if cerr := extras.PrintFormatRows(rows); cerr != nil {
			return nil, cerr
		}
		return containers, nil
	}

	if extras.OutputJSON {
		// Marshal once if we didn't already (for --file).
		if payloadBytes == nil {
			b, cerr := extras.MarshalJSON(containers)
			if cerr != nil {
				return nil, cerr
			}
			payloadBytes = b
		}

		hfjson.Print(payloadBytes)
		return containers, nil
	}

	// JSON output not requested; if quiet, return data only.
	if rest.QuietOutput {
		return containers, nil
	}

	fmt.Println()
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.SetStyle(table.StyleColoredYellowWhiteOnBlack)
	t.Style().Color.Header = text.Colors{text.FgHiWhite, text.Bg256Color(52)}
	t.Style().Format.Header = text.FormatDefault
	t.SortBy([]table.SortBy{
		{Name: "State", Mode: table.Asc},
		{Name: "Status", Mode: table.Asc},
		{Name: "Created", Mode: table.Dsc},
	})

	//stateRow := 0
	if !ExtendedContainerInfo {
		//stateRow = 4
		t.AppendHeader(table.Row{"Container ID", "Image", "Name", "Created", "State", "Status", "Command"})
	} else {
		//stateRow = 3
		t.AppendHeader(table.Row{"Image", "Name", "Created", "State", "Status", "Ports", "Mounts", "Command"})
	}

	// Option B: when there are no containers, append a single empty row to keep
	// the table borders and layout intact.
	if len(containers) == 0 {
		if !ExtendedContainerInfo {
			// 7 columns: ContainerID, Image, Name, Created, State, Status, Command
			t.AppendRow(table.Row{"", "", "", "", "", "", ""})
		} else {
			// 7 columns: Image, Name, Created, State, Status, Ports, Mounts, Command
			t.AppendRow(table.Row{"", "", "", "", "", "", "", ""})
		}
	} else {
		for _, container := range containers {
			containerImage := getImageTag(container.Image)
			prettyPorts := prettifyPortsList(container.Ports, "\n")
			prettyMounts := prettifyMounts(container.Mounts, "\n")

			if !ExtendedContainerInfo {
				t.AppendRow([]any{
					container.ID[:10],
					containerImage,
					container.Names[0][1:],
					time.Unix(container.Created, 0).Format("2006.01.02 15:04:05"),
					container.State,
					container.Status,
					container.Command,
				})
			} else {
				t.AppendRow([]interface{}{
					containerImage,
					container.Names[0][1:],
					time.Unix(container.Created, 0).Format("2006.01.02 15:04:05"),
					container.State,
					container.Status,
					prettyPorts,
					prettyMounts,
					container.Command,
				})
			}
		}
	}

	t.SortBy([]table.SortBy{
		{Name: "Created", Mode: table.Dsc},
		{Name: "Name", Mode: table.Dsc},
	})

	t.SetRowPainter(table.RowPainterWithAttributes(
		func(row table.Row, attr table.RowAttributes) text.Colors {
			fg := text.Fg256Color(0)
			staterow := 4

			if ExtendedContainerInfo {
				staterow = 3
			}

			// Alternating backgrounds
			bg := text.Bg256Color(244)
			if attr.NumberSorted%2 == 0 {
				bg = text.Bg256Color(246)
			}
			// VM state foreground
			switch row[staterow] {
			case "paused":
				fg = text.FgHiYellow
			case "exited":
				fg = text.Fg256Color(88)
			case "created":
				fg = text.Fg256Color(20)
				//case "Blocked", "Suspended", "Paused":
				//	fg = text.Fg256Color(58)
			}
			return text.Colors{fg, bg}
		},
	))
	t.Render()
	fmt.Println()
	return containers, nil
}
