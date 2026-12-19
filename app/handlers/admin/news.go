package admin

import (
	"html/template"
	"strconv"
	"strings"
	"time"

	"github.com/microcosm-cc/bluemonday"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

var htmlPolicy = bluemonday.UGCPolicy()

func init() {
	htmlPolicy.AllowRelativeURLs(true)
}

func sanitizeBody(input string) string {
	return htmlPolicy.Sanitize(input)
}

type NewsRow struct {
	ID       int64
	Title    string
	Subtitle string
	Image    string
	Enabled  bool
	Sort     int
}

type NewsIndexData struct {
	Shell    ShellData
	Keyword  string
	PerPage  int
	Page     int
	Total    int
	From     int
	To       int
	Rows     []NewsRow
	Pages    []int
	HasPrev  bool
	HasNext  bool
	PrevPage int
	NextPage int
}

func strOr(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// displayImage resolves a stored news image for admin thumbnails/previews:
// empty stays empty (so the "no image" state shows), legacy seeded paths
// fall back to a stand-in photo, real uploads pass through unchanged.
func displayImage(s string, id int64) string {
	if s == "" {
		return ""
	}
	return models.NewsImageURL(&s, id)
}

func ListNews(r *web.Request) *web.Response {
	keyword := strings.TrimSpace(r.URL.Query().Get("q"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	switch perPage {
	case 10, 20, 50:
	default:
		perPage = 20
	}

	items, err := models.SearchNews(r, keyword, false)
	if err != nil {
		return web.Fail(err)
	}
	total := len(items)
	pages := (total + perPage - 1) / perPage
	if pages < 1 {
		pages = 1
	}
	if page > pages {
		page = pages
	}
	start := (page - 1) * perPage
	end := start + perPage
	if end > total {
		end = total
	}
	if start > total {
		start = total
	}

	data := NewsIndexData{
		Shell: shell(r, "news", "最新消息"), Keyword: keyword,
		PerPage: perPage, Page: page, Total: total,
		From: start + 1, To: end,
		HasPrev: page > 1, HasNext: page < pages,
		PrevPage: page - 1, NextPage: page + 1,
	}
	if total == 0 {
		data.From = 0
	}
	for i := 1; i <= pages; i++ {
		data.Pages = append(data.Pages, i)
	}
	for _, n := range items[start:end] {
		data.Rows = append(data.Rows, NewsRow{
			ID: n.ID, Title: n.Title, Subtitle: strOr(n.Subtitle),
			Image: displayImage(strOr(n.Image), n.ID), Enabled: n.Enabled, Sort: n.Sort,
		})
	}
	return web.View("admin.news_index", data)
}

type NewsFormData struct {
	Shell    ShellData
	IsEdit   bool
	ID       int64
	Title    string
	Sub      string
	Summary  string
	Body     string
	BodyHTML template.HTML
	Link     string
	Sort     string
	Enabled  bool
	Image    string
	ImageURL string
	Error    string
	Saved    bool
}

func blankForm(r *web.Request) NewsFormData {
	return NewsFormData{Shell: shell(r, "news", "新增最新消息"), Enabled: true}
}

func ShowNewsCreate(r *web.Request) *web.Response {
	return web.View("admin.news_edit", blankForm(r))
}

func parseNewsForm(r *web.Request) (NewsFormData, string) {
	if err := r.ParseForm(); err != nil {
		return NewsFormData{}, "表單解析失敗。"
	}
	sortStr := strings.TrimSpace(r.FormValue("sort"))
	if sortStr == "" {
		sortStr = "0"
	}
	if _, err := strconv.Atoi(sortStr); err != nil {
		return NewsFormData{}, "排序必須是數字。"
	}
	form := NewsFormData{
		Title:   strings.TrimSpace(r.FormValue("title")),
		Sub:     strings.TrimSpace(r.FormValue("subtitle")),
		Summary: strings.TrimSpace(r.FormValue("summary")),
		Body:    sanitizeBody(r.FormValue("body")),
		Link:    strings.TrimSpace(r.FormValue("link")),
		Sort:    sortStr,
		Enabled: r.FormValue("enabled") == "on",
		Image:   strings.TrimSpace(r.FormValue("image")),
	}
	if form.Title == "" {
		return form, "請填寫標題。"
	}
	if form.Image == "" {
		return form, "請上傳消息圖片。"
	}
	return form, ""
}

func nextNewsSort(r *web.Request) (int, error) {
	n, err := db.Table("news").Count(r)
	if err != nil {
		return 0, err
	}
	if n == 0 {
		return 1, nil
	}
	top, err := db.Table("news").OrderByDesc("sort").First[models.News](r)
	if err != nil {
		return 0, err
	}
	return top.Sort + 1, nil
}

func StoreNews(r *web.Request) *web.Response {
	form, msg := parseNewsForm(r)
	form.Shell = shell(r, "news", "新增最新消息")
	form.ImageURL = displayImage(form.Image, form.ID)
	form.BodyHTML = template.HTML(form.Body)
	if msg != "" {
		form.Error = msg
		return web.View("admin.news_edit", form)
	}
	sort := 0
	if form.Sort != "0" {
		sort, _ = strconv.Atoi(form.Sort)
	} else {
		var err error
		sort, err = nextNewsSort(r)
		if err != nil {
			return web.Fail(err)
		}
	}
	now := time.Now().UTC()
	_, err := db.Table("news").InsertGetID(r, db.Values{
		"title": form.Title, "subtitle": nullIf(form.Sub),
		"summary": nullIf(form.Summary), "body": nullIf(form.Body),
		"image": form.Image, "link": nullIf(form.Link),
		"sort": sort, "enabled": form.Enabled,
		"created_at": now, "updated_at": now,
	})
	if err != nil {
		form.Error = "儲存失敗請再試一次。"
		return web.View("admin.news_edit", form)
	}
	return web.Redirect("/backend/news")
}

func nullIf(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func ShowNewsEdit(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("news"), 10, 64)
	if err != nil {
		return web.Fail(err)
	}
	n, err := models.FindNews(r, id)
	if err != nil {
		return web.Fail(err)
	}
	body := strOr(n.Body)
	return web.View("admin.news_edit", NewsFormData{
		Shell: shell(r, "news", "編輯最新消息"), IsEdit: true, ID: n.ID,
		Title: n.Title, Sub: strOr(n.Subtitle), Summary: strOr(n.Summary),
		Body: body, BodyHTML: template.HTML(body), Link: strOr(n.Link),
		Sort: strconv.Itoa(n.Sort), Enabled: n.Enabled, Image: strOr(n.Image),
		ImageURL: displayImage(strOr(n.Image), n.ID),
		Saved:    r.URL.Query().Get("saved") == "1",
	})
}

func UpdateNews(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("news"), 10, 64)
	if err != nil {
		return web.Fail(err)
	}
	form, msg := parseNewsForm(r)
	form.Shell = shell(r, "news", "編輯最新消息")
	form.ImageURL = displayImage(form.Image, id)
	form.IsEdit = true
	form.ID = id
	form.BodyHTML = template.HTML(form.Body)
	if msg != "" {
		form.Error = msg
		return web.View("admin.news_edit", form)
	}
	sort, _ := strconv.Atoi(form.Sort)
	_, err = db.Table("news").Where("id", "=", id).Update(r, db.Values{
		"title": form.Title, "subtitle": nullIf(form.Sub),
		"summary": nullIf(form.Summary), "body": nullIf(form.Body),
		"image": form.Image, "link": nullIf(form.Link),
		"sort": sort, "enabled": form.Enabled,
		"updated_at": time.Now().UTC(),
	})
	if err != nil {
		form.Error = "儲存失敗請再試一次。"
		return web.View("admin.news_edit", form)
	}
	return web.Redirect("/backend/news/" + strconv.FormatInt(id, 10) + "/edit?saved=1")
}

func DestroyNews(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("news"), 10, 64)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Table("news").Where("id", "=", id).Delete(r); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"ok": true})
}

func ToggleNews(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("news"), 10, 64)
	if err != nil {
		return web.Fail(err)
	}
	var payload struct {
		Enabled bool `json:"enabled"`
	}
	if err := r.JSONInto(&payload); err != nil {
		payload.Enabled = r.FormValue("enabled") == "1" || r.FormValue("enabled") == "on"
	}
	if _, err := db.Table("news").Where("id", "=", id).Update(r, db.Values{
		"enabled": payload.Enabled, "updated_at": time.Now().UTC(),
	}); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"ok": true, "enabled": payload.Enabled})
}

func MoveNews(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("news"), 10, 64)
	if err != nil {
		return web.Fail(err)
	}
	dir := r.FormValue("dir")
	if dir == "" {
		var payload struct {
			Dir string `json:"dir"`
		}
		_ = r.JSONInto(&payload)
		dir = payload.Dir
	}
	items, err := models.ListNews(r, false)
	if err != nil {
		return web.Fail(err)
	}
	idx := -1
	for i, n := range items {
		if n.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return web.Fail(web.Errorf(404, "找不到該筆消息"))
	}
	swap := -1
	if dir == "up" && idx > 0 {
		swap = idx - 1
	}
	if dir == "down" && idx < len(items)-1 {
		swap = idx + 1
	}
	if swap >= 0 {
		now := time.Now().UTC()
		a, b := items[idx], items[swap]
		if _, err := db.Table("news").Where("id", "=", a.ID).Update(r, db.Values{"sort": b.Sort, "updated_at": now}); err != nil {
			return web.Fail(err)
		}
		if a.Sort == b.Sort {
			// Distinct order guaranteed by nudging the moved row.
			adjust := 1
			if dir == "up" {
				adjust = -1
			}
			if _, err := db.Table("news").Where("id", "=", a.ID).Update(r, db.Values{"sort": b.Sort + adjust, "updated_at": now}); err != nil {
				return web.Fail(err)
			}
		} else if _, err := db.Table("news").Where("id", "=", b.ID).Update(r, db.Values{"sort": a.Sort, "updated_at": now}); err != nil {
			return web.Fail(err)
		}
	}
	return web.JSON(map[string]any{"ok": true})
}
