package app

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
)

// zoomBrowserFrame is the browser's split transmit/place form with a genuine
// bitmap, so a clipped cell rectangle also has a meaningful source crop.
func zoomBrowserFrame(t *testing.T) string {
	t.Helper()
	var compressed bytes.Buffer
	zw := zlib.NewWriter(&compressed)
	if _, err := zw.Write(bytes.Repeat([]byte{220, 40, 20}, 100*100)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	payload := base64.StdEncoding.EncodeToString(compressed.Bytes())
	return "\x1b[?2026h\x1b_Ga=t,f=24,o=z,s=100,v=100,i=1,q=2;" + payload +
		"\x1b\\\x1b_Ga=p,i=1,p=1,c=10,r=5,C=1,q=2\x1b\\\x1b[?2026l"
}

func assertZoomPaneSlices(t *testing.T, h *syncHoldHarness, id string, wantCols, wantRows int) {
	t.Helper()
	info := h.info[id]
	visible := 0
	for _, placement := range h.kp.placements[id] {
		if placement.Hidden {
			continue
		}
		for _, slice := range placement.Slices {
			visible++
			if slice.HostX < info.WindowX+info.ContentOffsetX || slice.HostY < info.WindowY+info.ContentOffsetY ||
				slice.HostX+slice.Cols > info.WindowX+info.Width-info.ContentOffsetX ||
				slice.HostY+slice.Rows > info.WindowY+info.Height-info.ContentOffsetY {
				t.Fatalf("image escaped pane: slice=%+v pane=%+v", slice, *info)
			}
			if slice.Cols != wantCols || slice.Rows != wantRows {
				t.Fatalf("image cells = %dx%d, want %dx%d", slice.Cols, slice.Rows, wantCols, wantRows)
			}
		}
	}
	if visible == 0 {
		t.Fatal("the browser frame disappeared instead of being clipped")
	}
}

func TestKittyZoomOutClipsStaleBrowserFrame(t *testing.T) {
	h := newSyncHoldHarness(t)
	browser := h.pane("browser", 0)
	other := h.pane("other", 40)
	frame := zoomBrowserFrame(t)
	browser.write(frame)
	other.write(frame)
	h.tick()
	assertZoomPaneSlices(t, h, "browser", 10, 5)
	otherID := h.kp.imageIDMap["other"][1]

	// The visual box has shrunk during unzoom, while the guest's announced
	// terminal dimensions and the image still describe its larger viewport.
	info := h.info["browser"]
	info.Width, info.Height = 6, 4
	out := h.tick()
	assertZoomPaneSlices(t, h, "browser", 6, 4)
	if !strings.Contains(lastPlacement(out), "c=6,r=4") {
		t.Fatalf("zoom-out did not re-place the clipped image: %q", out)
	}
	if !strings.Contains(lastPlacement(out), "x=0,y=0,w=60,h=80") {
		t.Fatalf("zoom-out scaled the whole bitmap instead of cropping it: %q", out)
	}
	if strings.Contains(out, fmt.Sprintf("a=d,d=i,i=%d,", otherID)) {
		t.Fatal("zooming the browser deleted the other pane's image")
	}

	// The browser can keep streaming the old frame while the resize is pending.
	// Its replacement must end the same render pass within the smaller pane.
	browser.write(frame)
	out = h.tick()
	assertZoomPaneSlices(t, h, "browser", 6, 4)
	if !strings.Contains(lastPlacement(out), "c=6,r=4") {
		t.Fatalf("streamed stale frame was not clipped: %q", out)
	}

	// A border introduced on restore is part of the painted pane, not content.
	info.WindowX, info.WindowY = 3, 2
	info.Width, info.Height = 8, 6
	info.ContentOffsetX, info.ContentOffsetY = 1, 1
	h.tick()
	assertZoomPaneSlices(t, h, "browser", 6, 4)

	// Zoom back out to the large box before the guest receives the new size:
	// its small, announced viewport must not be stretched to the larger box.
	info.Width, info.Height = 40, 24
	info.ContentOffsetX, info.ContentOffsetY = 0, 0
	info.ContentWidth, info.ContentHeight = 6, 4
	h.tick()
	assertZoomPaneSlices(t, h, "browser", 6, 4)
	info.ContentWidth, info.ContentHeight = 40, 24
	browser.write(frame)
	h.tick()
	assertZoomPaneSlices(t, h, "browser", 10, 5)
}

func TestKittyZoomOutClipsRemoteVideoToPane(t *testing.T) {
	h := newSyncHoldHarness(t)
	h.pane("browser", 0)
	state := &remoteVideoState{cols: 10, rows: 5, imgCols: 10, imgRows: 5, pxWidth: 100, pxHeight: 100}
	h.kp.remoteVideo["browser"] = map[uint32]*remoteVideoState{9: state}
	h.tick()
	info := h.info["browser"]
	info.Width, info.Height = 6, 4
	out := h.tick()
	if state.hidden || state.showCols != 6 || state.showRows != 4 {
		t.Fatalf("remote video exceeds pane or disappeared: %+v", state)
	}
	cols, rows, sourceW, sourceH := state.showGeometry()
	if cols != 6 || rows != 4 || sourceW != 60 || sourceH != 80 {
		t.Fatalf("remote crop = cells %dx%d, source %dx%d", cols, rows, sourceW, sourceH)
	}
	if !strings.Contains(out, "c=6,r=4") {
		t.Fatalf("remote video was not re-placed inside its pane: %q", out)
	}
}
