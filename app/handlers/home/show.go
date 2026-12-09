package home

import (
	"strings"
	"unicode/utf8"

	"go.laravel.com/web"

	"app/models"
)

type Feature struct {
	Icon  string
	Title string
	Desc  string
}

type DishView struct {
	Name string
	Desc string
}

type NewsView struct {
	Title   string
	Summary string
	Date    string
}

type TestimonialView struct {
	Name      string
	ShortName string
	Body      string
	Stars     string
}

type StoreView struct {
	Name    string
	Address string
	Phone   string
	MapsURL string
	FbURL   string
}

type PageData struct {
	Features     []Feature
	Dishes       []DishView
	News         []NewsView
	Stores       []StoreView
	Testimonials []TestimonialView
}

func strVal(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func firstRune(s string) string {
	if s == "" {
		return ""
	}
	r, _ := utf8.DecodeRuneInString(s)
	return string(r)
}

func Show(r *web.Request) *web.Response {
	dishes, err := models.ListDishes(r, true)
	if err != nil {
		return web.Fail(err)
	}
	news, err := models.ListNews(r, true)
	if err != nil {
		return web.Fail(err)
	}
	stores, err := models.ListStores(r)
	if err != nil {
		return web.Fail(err)
	}
	testimonials, err := models.ListTestimonials(r)
	if err != nil {
		return web.Fail(err)
	}

	data := PageData{
		Features: []Feature{
			{Icon: "🍲", Title: "海陸講究", Desc: "每日直送 · 香濃湯底"},
			{Icon: "🥩", Title: "嚴選食材", Desc: "精選肉品新鮮海鮮"},
			{Icon: "🥬", Title: "新鮮蔬菜", Desc: "產地直送爽脆配菜"},
			{Icon: "🍨", Title: "自助吧暢享", Desc: "飲品 · 冰品自由暢享"},
			{Icon: "👨‍👩‍👧", Title: "聚餐首選", Desc: "多人同樂闔家用餐"},
		},
	}

	for i, d := range dishes {
		if i >= 4 {
			break
		}
		data.Dishes = append(data.Dishes, DishView{Name: d.Name, Desc: strVal(d.Description)})
	}
	for i, n := range news {
		if i >= 4 {
			break
		}
		data.News = append(data.News, NewsView{
			Title:   n.Title,
			Summary: strVal(n.Summary),
			Date:    n.CreatedAt.Format("2006.01.02"),
		})
	}
	for _, s := range stores {
		data.Stores = append(data.Stores, StoreView{
			Name: s.Name, Address: s.Address, Phone: s.Phone,
			MapsURL: strVal(s.MapsURL), FbURL: strVal(s.FbURL),
		})
	}
	for _, t := range testimonials {
		stars := t.Stars
		if stars < 1 {
			stars = 5
		}
		if stars > 5 {
			stars = 5
		}
		data.Testimonials = append(data.Testimonials, TestimonialView{
			Name: t.Name, ShortName: firstRune(t.Name), Body: t.Body,
			Stars: strings.Repeat("★", stars),
		})
	}

	return web.View("home", data)
}
