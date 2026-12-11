package server_test

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type cameraJSON struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Serials          []string `json:"serials"`
	LayoutSignatures []string `json:"layoutSignatures"`
}

func sendJSON(t *testing.T, srv *httptest.Server, method, path string, body any) (*http.Response, []byte) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req, err := http.NewRequest(method, srv.URL+"/api/camera-ingester"+path, &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out bytes.Buffer
	_, _ = out.ReadFrom(resp.Body)
	return resp, out.Bytes()
}

func createCamera(t *testing.T, srv *httptest.Server, name string) cameraJSON {
	t.Helper()
	resp, body := sendJSON(t, srv, http.MethodPost, "/cameras", map[string]string{"name": name})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create camera status = %d", resp.StatusCode)
	}
	var c cameraJSON
	if err := json.Unmarshal(body, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func listCameras(t *testing.T, srv *httptest.Server) []cameraJSON {
	t.Helper()
	_, body := get(t, srv, "/api/camera-ingester/cameras")
	var out []cameraJSON
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func startImportWith(t *testing.T, srv *httptest.Server, body map[string]string) (*http.Response, importJSON) {
	t.Helper()
	resp, raw := sendJSON(t, srv, http.MethodPost, "/imports", body)
	if resp.StatusCode == http.StatusConflict {
		t.Fatalf("start import refused: %s", raw)
	}
	var imp importJSON
	_ = json.Unmarshal(raw, &imp)
	return resp, imp
}

func relabel(t *testing.T, srv *httptest.Server, importID string, cameraID *string) (*http.Response, importJSON) {
	t.Helper()
	resp, raw := sendJSON(t, srv, http.MethodPut, "/imports/"+importID+"/camera", map[string]*string{"cameraId": cameraID})
	var imp importJSON
	_ = json.Unmarshal(raw, &imp)
	return resp, imp
}

// exifTIFF builds a minimal little-endian TIFF whose Exif IFD holds BodySerialNumber.
func exifTIFF(serial string) []byte {
	le := binary.LittleEndian
	var b bytes.Buffer
	b.WriteString("II")
	_ = binary.Write(&b, le, uint16(42))
	_ = binary.Write(&b, le, uint32(8))
	entry := func(tag, typ uint16, count, value uint32) {
		_ = binary.Write(&b, le, tag)
		_ = binary.Write(&b, le, typ)
		_ = binary.Write(&b, le, count)
		_ = binary.Write(&b, le, value)
	}
	_ = binary.Write(&b, le, uint16(1))
	entry(0x8769, 4, 1, 26)
	_ = binary.Write(&b, le, uint32(0))
	_ = binary.Write(&b, le, uint16(1))
	entry(0xA431, 2, uint32(len(serial)+1), 44)
	_ = binary.Write(&b, le, uint32(0))
	b.WriteString(serial)
	b.WriteByte(0)
	return b.Bytes()
}

func exifJPEG(serial string) []byte {
	tiff := exifTIFF(serial)
	payload := append([]byte("Exif\x00\x00"), tiff...)
	var b bytes.Buffer
	b.Write([]byte{0xFF, 0xD8, 0xFF, 0xE1})
	_ = binary.Write(&b, binary.BigEndian, uint16(len(payload)+2))
	b.Write(payload)
	b.Write([]byte{0xFF, 0xD9})
	return b.Bytes()
}

func TestCamerasCanBeCreatedNamedAndRenamed(t *testing.T) {
	srv, _ := newIngesterServer(t)

	a := createCamera(t, srv, "A7 IV")
	if a.ID == "" || a.Name != "A7 IV" {
		t.Fatalf("camera = %+v", a)
	}
	resp, _ := sendJSON(t, srv, http.MethodPatch, "/cameras/"+a.ID, map[string]string{"name": "Studio body"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("rename status = %d", resp.StatusCode)
	}
	if got := listCameras(t, srv); len(got) != 1 || got[0].Name != "Studio body" {
		t.Fatalf("cameras = %+v", got)
	}
}

func TestCameraNameIsRequiredAndRenamingUnknownCameraIs404(t *testing.T) {
	srv, _ := newIngesterServer(t)

	if resp, _ := sendJSON(t, srv, http.MethodPost, "/cameras", map[string]string{"name": "  "}); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("blank create status = %d", resp.StatusCode)
	}
	if resp, _ := sendJSON(t, srv, http.MethodPatch, "/cameras/nope", map[string]string{"name": "x"}); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("rename unknown status = %d", resp.StatusCode)
	}
	c := createCamera(t, srv, "A7")
	if resp, _ := sendJSON(t, srv, http.MethodPatch, "/cameras/"+c.ID, map[string]string{"name": ""}); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("blank rename status = %d", resp.StatusCode)
	}
}

func TestImportIsStoredUnderItsCameraAndTimestamp(t *testing.T) {
	srv, dir := newIngesterServer(t)
	cam := createCamera(t, srv, "A7 IV")

	resp, imp := startImportWith(t, srv, map[string]string{"cameraId": cam.ID})
	if resp.StatusCode != http.StatusCreated || imp.CameraID != cam.ID || imp.Directory != "a7-iv/20260304-050707" {
		t.Fatalf("status = %d import = %+v", resp.StatusCode, imp)
	}
	uploadMedia(t, srv, imp.ID, "DCIM/100MSDCF/A.ARW", "raw")
	if _, ok := dir.Content("a7-iv/20260304-050707/DCIM/100MSDCF/A.ARW"); !ok {
		t.Fatalf("stored %v", dir.Paths())
	}
}

func TestStartingAnImportForAnUnknownCameraIsRejected(t *testing.T) {
	srv, _ := newIngesterServer(t)
	if resp, _ := startImportWith(t, srv, map[string]string{"cameraId": "nope"}); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestCamerasWithTheSameNameGetSeparateDirectories(t *testing.T) {
	srv, _ := newIngesterServer(t)
	a := createCamera(t, srv, "A7")
	b := createCamera(t, srv, "A7")
	_, ia := startImportWith(t, srv, map[string]string{"cameraId": a.ID})
	uploadMedia(t, srv, ia.ID, "DCIM/A.JPG", "1")
	completeImport(t, srv, ia.ID)
	_, ib := startImportWith(t, srv, map[string]string{"cameraId": b.ID})
	if strings.SplitN(ia.Directory, "/", 2)[0] == strings.SplitN(ib.Directory, "/", 2)[0] {
		t.Fatalf("directories %q and %q share a camera folder", ia.Directory, ib.Directory)
	}
}

func identify(t *testing.T, srv *httptest.Server, layoutSignature string, photo []byte) *cameraJSON {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/api/camera-ingester/cameras/identify?layoutSignature="+layoutSignature, bytes.NewReader(photo))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("identify status = %d", resp.StatusCode)
	}
	var out struct {
		Camera *cameraJSON `json:"camera"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out.Camera
}

func TestSerialIsLearnedFromTheFirstUploadedPhotoAndMatchesLaterCards(t *testing.T) {
	srv, _ := newIngesterServer(t)
	cam := createCamera(t, srv, "A7 IV")
	_, imp := startImportWith(t, srv, map[string]string{"cameraId": cam.ID})

	uploadMedia(t, srv, imp.ID, "DCIM/100MSDCF/A.ARW", string(exifTIFF("SN-1234")))

	if got := listCameras(t, srv); len(got) != 1 || len(got[0].Serials) != 1 || got[0].Serials[0] != "SN-1234" {
		t.Fatalf("cameras = %+v", got)
	}
	if got := identify(t, srv, "", exifJPEG("SN-1234")); got == nil || got.ID != cam.ID {
		t.Fatalf("identified = %+v", got)
	}
	if got := identify(t, srv, "", exifJPEG("SN-9999")); got != nil {
		t.Fatalf("identified other body as %+v", got)
	}
}

func TestOnlyTheFirstSerialIsLearnedPerCamera(t *testing.T) {
	srv, _ := newIngesterServer(t)
	cam := createCamera(t, srv, "A7 IV")
	_, imp := startImportWith(t, srv, map[string]string{"cameraId": cam.ID})

	uploadMedia(t, srv, imp.ID, "DCIM/100MSDCF/A.JPG", string(exifJPEG("SN-1")))
	uploadMedia(t, srv, imp.ID, "DCIM/100MSDCF/B.JPG", string(exifJPEG("SN-2")))

	if got := listCameras(t, srv); len(got[0].Serials) != 1 || got[0].Serials[0] != "SN-1" {
		t.Fatalf("serials = %v", got[0].Serials)
	}
}

func TestPhotosWithoutExifAndUnlabelledImportsLearnNothing(t *testing.T) {
	srv, _ := newIngesterServer(t)
	cam := createCamera(t, srv, "A7 IV")
	_, labelled := startImportWith(t, srv, map[string]string{"cameraId": cam.ID})

	if resp, outcome := uploadMedia(t, srv, labelled.ID, "DCIM/A.JPG", "not an image"); resp.StatusCode != http.StatusOK || outcome != "verified" {
		t.Fatalf("status = %d outcome = %q", resp.StatusCode, outcome)
	}
	completeImport(t, srv, labelled.ID)
	unlabelled := startImport(t, srv)
	uploadMedia(t, srv, unlabelled.ID, "DCIM/B.JPG", string(exifJPEG("SN-1")))

	if got := listCameras(t, srv); len(got[0].Serials) != 0 {
		t.Fatalf("serials = %v", got[0].Serials)
	}
}

func TestLayoutSignatureIsLearnedWhenAnImportStartsAndMatchesLaterCards(t *testing.T) {
	srv, _ := newIngesterServer(t)
	cam := createCamera(t, srv, "A7 IV")
	other := createCamera(t, srv, "ZV-E10")
	startImportWith(t, srv, map[string]string{"cameraId": cam.ID, "layoutSignature": "DCIM/100MSDCF|PRIVATE/M4ROOT"})

	if got := identify(t, srv, url.QueryEscape("DCIM/100MSDCF|PRIVATE/M4ROOT"), nil); got == nil || got.ID != cam.ID {
		t.Fatalf("identified = %+v", got)
	}
	if got := identify(t, srv, url.QueryEscape("DCIM/100MSDCF"), nil); got != nil {
		t.Fatalf("identified unseen layout as %+v", got)
	}
	_ = other
}

func TestSerialMatchWinsOverLayoutMatch(t *testing.T) {
	srv, _ := newIngesterServer(t)
	byLayout := createCamera(t, srv, "Old")
	bySerial := createCamera(t, srv, "New")
	_, first := startImportWith(t, srv, map[string]string{"cameraId": byLayout.ID, "layoutSignature": "L"})
	uploadMedia(t, srv, first.ID, "DCIM/A.JPG", "1")
	completeImport(t, srv, first.ID)
	_, imp := startImportWith(t, srv, map[string]string{"cameraId": bySerial.ID})
	uploadMedia(t, srv, imp.ID, "DCIM/A.JPG", string(exifJPEG("SN-7")))

	if got := identify(t, srv, "L", exifJPEG("SN-7")); got == nil || got.ID != bySerial.ID {
		t.Fatalf("identified = %+v", got)
	}
}

func TestRelabellingACompleteImportMovesItsMediaUnderTheNewCamera(t *testing.T) {
	srv, dir := newIngesterServer(t)
	a := createCamera(t, srv, "A7 IV")
	b := createCamera(t, srv, "ZV-E10")
	_, imp := startImportWith(t, srv, map[string]string{"cameraId": a.ID})
	uploadMedia(t, srv, imp.ID, "DCIM/100MSDCF/A.JPG", "jpg")
	completeImport(t, srv, imp.ID)

	resp, got := relabel(t, srv, imp.ID, &b.ID)
	if resp.StatusCode != http.StatusOK || got.CameraID != b.ID || got.Camera != "ZV-E10" || got.Directory != "zv-e10/20260304-050707" {
		t.Fatalf("status = %d import = %+v", resp.StatusCode, got)
	}
	if paths := dir.Paths(); len(paths) != 1 || paths[0] != "zv-e10/20260304-050707/DCIM/100MSDCF/A.JPG" {
		t.Fatalf("stored %v", paths)
	}

	resp, got = relabel(t, srv, imp.ID, nil)
	if resp.StatusCode != http.StatusOK || got.CameraID != "" || got.Directory != "unlabelled/20260304-050707" {
		t.Fatalf("status = %d import = %+v", resp.StatusCode, got)
	}
	if paths := dir.Paths(); len(paths) != 1 || paths[0] != "unlabelled/20260304-050707/DCIM/100MSDCF/A.JPG" {
		t.Fatalf("stored %v", paths)
	}
	if kept := getImport(t, srv, imp.ID); kept.Directory != got.Directory {
		t.Fatalf("detail = %+v", kept)
	}
}

func TestRelabellingRejectsUnknownImportsUnknownCamerasAndImportsInProgress(t *testing.T) {
	srv, _ := newIngesterServer(t)
	cam := createCamera(t, srv, "A7 IV")
	imp := startImport(t, srv)

	if resp, _ := relabel(t, srv, "nope", &cam.ID); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown import status = %d", resp.StatusCode)
	}
	if resp, _ := relabel(t, srv, imp.ID, &cam.ID); resp.StatusCode != http.StatusConflict {
		t.Fatalf("in progress status = %d", resp.StatusCode)
	}
	uploadMedia(t, srv, imp.ID, "DCIM/A.JPG", "1")
	completeImport(t, srv, imp.ID)
	unknown := "nope"
	if resp, _ := relabel(t, srv, imp.ID, &unknown); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("unknown camera status = %d", resp.StatusCode)
	}
}
