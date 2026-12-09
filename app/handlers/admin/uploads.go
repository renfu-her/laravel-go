package admin

import (
	"bytes"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"sort"
	"strings"
	"time"

	"go.laravel.com/storage"
	"go.laravel.com/web"
)

// webpEnabled reports whether uploads are converted to WebP.
// WebP encoding needs CGO (libwebp) and this environment has no C compiler,
// so uploads are stored in their original format. Flip this to true and route
// encoding through the converter once a CGO toolchain is available.
const webpEnabled = false

const maxUploadBytes = 5 << 20 // 5MB

func failUpload(message string, status int) *web.Response {
	return web.JSON(map[string]any{"ok": false, "message": message}).WithStatus(status)
}

// StoreUpload accepts one image (PNG/JPG/GIF, ≤5MB) and stores it on the
// public disk, returning its URL. Files keep their original bytes.
func StoreUpload(r *web.Request) *web.Response {
	var form struct {
		File *web.Upload `json:"file"`
	}
	if err := r.BindInto(&form); err != nil || form.File == nil {
		return failUpload("請選擇要上傳的圖片。", 422)
	}
	up := form.File
	if up.Size > maxUploadBytes {
		return failUpload("檔案太大（上限 5MB）。", 422)
	}
	switch up.ContentType() {
	case "image/png", "image/jpeg", "image/gif":
	default:
		return failUpload("只支援 PNG、JPG、GIF。", 422)
	}
	f, err := up.Open()
	if err != nil {
		return failUpload("讀取檔案失敗。", 422)
	}
	raw := new(bytes.Buffer)
	if _, err := raw.ReadFrom(f); err != nil {
		f.Close()
		return failUpload("讀取檔案失敗。", 422)
	}
	f.Close()
	if _, _, err := image.Decode(bytes.NewReader(raw.Bytes())); err != nil {
		return failUpload("圖片解碼失敗。", 422)
	}
	disk := storage.Use("public")
	path, err := up.Store(r, disk, "uploads/"+time.Now().UTC().Format("200601"))
	if err != nil {
		return failUpload("存檔失敗請再試一次。", 500)
	}
	link, err := disk.URL(r, path)
	if err != nil {
		return failUpload("存檔失敗請再試一次。", 500)
	}
	return web.JSON(map[string]any{"ok": true, "url": link, "size": up.Size})
}

type UploadRow struct {
	URL  string
	Name string
}

func ListUploads(r *web.Request) *web.Response {
	disk := storage.Use("public")
	var paths []string
	for p, err := range disk.AllFiles(r, "uploads") {
		if err != nil {
			return web.Fail(err)
		}
		lower := strings.ToLower(p)
		if strings.HasSuffix(lower, ".webp") || strings.HasSuffix(lower, ".png") ||
			strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".jpeg") ||
			strings.HasSuffix(lower, ".gif") {
			paths = append(paths, p)
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(paths)))
	if len(paths) > 24 {
		paths = paths[:24]
	}
	rows := make([]UploadRow, 0, len(paths))
	for _, p := range paths {
		link, err := disk.URL(r, p)
		if err != nil {
			continue
		}
		rows = append(rows, UploadRow{URL: link, Name: p})
	}
	return web.View("admin.uploads", map[string]any{
		"Shell": shell(r, "uploads", "圖片上傳"),
		"Rows":  rows,
	})
}
