package home

import (
	"net/url"
	"regexp"
	"strconv"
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
	Name   string
	Desc   string
	Price  string
	Badge  string
	Image  string
	Alt    string
	Source string
}

type NewsView struct {
	Title   string
	Summary string
	Date    string
	Image   string
	Alt     string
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

var houseNoRe = regexp.MustCompile(`\d+(-\d+)?號`)

// mapSearchURL builds an OpenStreetMap search from street and district only
// (house number stripped), per the taste-skill address rule.
func mapSearchURL(address string) string {
	q := houseNoRe.ReplaceAllString(address, "")
	q = strings.TrimSpace(q)
	if q == "" {
		return ""
	}
	return "https://www.openstreetmap.org/search?query=" + url.QueryEscape(q)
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
			{Icon: "flame", Title: "鮮熬湯底", Desc: "每日現熬 · 香濃暖胃"},
			{Icon: "meat", Title: "嚴選食材", Desc: "精選肉品新鮮海鮮"},
			{Icon: "leaf", Title: "新鮮蔬菜", Desc: "產地直送爽脆配菜"},
			{Icon: "cup", Title: "自助吧暢享", Desc: "飲品 · 冰品自由暢享"},
			{Icon: "users", Title: "聚餐首選", Desc: "多人同樂闔家用餐"},
		},
	}

	for i, d := range dishes {
		if i >= 4 {
			break
		}
		data.Dishes = append(data.Dishes, DishView{
			Name:   d.Name,
			Desc:   strVal(d.Description),
			Price:  "NT$ " + strconv.Itoa(d.PriceCents/100),
			Badge:  strVal(d.Badge),
			Image:  models.DishImageURL(d.Image, i),
			Alt:    d.Name + "，鍋物與配料",
			Source: models.DishImageSource(d.Image),
		})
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
			MapsURL: mapSearchURL(s.Address), FbURL: strVal(s.FbURL),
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
