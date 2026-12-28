package unpackerr

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"golift.io/starr/lidarr"
	"golift.io/xtractr"
)

// splitImportCommand runs importSplitFlacTracks against a Lidarr that answers with list,
// and returns the command Lidarr received, or nil when none was sent.
func splitImportCommand(t *testing.T, list []*lidarr.ManualImportOutput) *lidarr.ManualImportCommandRequest {
	t.Helper()

	var sent *lidarr.ManualImportCommandRequest

	api := httptest.NewServer(http.HandlerFunc(func(resp http.ResponseWriter, req *http.Request) {
		resp.Header().Set("Content-Type", "application/json")

		if req.Method != http.MethodPost {
			if err := json.NewEncoder(resp).Encode(list); err != nil {
				t.Errorf("writing manual import list: %v", err)
			}

			return
		}

		sent = &lidarr.ManualImportCommandRequest{}
		if err := json.NewDecoder(req.Body).Decode(sent); err != nil {
			t.Errorf("reading command: %v", err)
		}

		_, _ = resp.Write([]byte(`{"id":1}`))
	}))
	defer api.Close()

	server := &LidarrConfig{}
	server.URL = api.URL
	server.APIKey = "0123456789abcdef0123456789abcdef"
	server.connect()

	item := &Extract{Path: "/downloads/album", Resp: &xtractr.Response{}}
	for _, out := range list {
		item.Resp.NewFiles = append(item.Resp.NewFiles, out.Path)
	}

	New().importSplitFlacTracks(item, server)

	return sent
}

func TestSplitImportSkipsFilesWithoutTrack(t *testing.T) {
	t.Parallel()

	const (
		matched   = "/downloads/album/CD2/01 - Rip It Up.flac"
		unmatched = "/downloads/album/CD2/13 - I Want You.flac"
	)

	sent := splitImportCommand(t, []*lidarr.ManualImportOutput{
		{Path: matched, Tracks: []*lidarr.Track{{ID: 7}}},
		{Path: unmatched},
	})
	if sent == nil {
		t.Fatal("the matched file was not sent to Lidarr")
	}

	if len(sent.Files) != 1 || sent.Files[0].Path != matched || !slices.Equal(sent.Files[0].TrackIDs, []int64{7}) {
		t.Fatalf("sent %d files, want only %q", len(sent.Files), matched)
	}
}

func TestSplitImportSendsNothingWithoutTracks(t *testing.T) {
	t.Parallel()

	sent := splitImportCommand(t, []*lidarr.ManualImportOutput{{Path: "/downloads/album/01 - Intro.flac"}})
	if sent != nil {
		t.Fatalf("sent %d files that Lidarr matched to no track", len(sent.Files))
	}
}
