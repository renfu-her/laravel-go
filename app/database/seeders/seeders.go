package seeders

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func strptr(s string) *string { return &s }

func database(ctx context.Context) error {
	now := time.Now().UTC()

	if err := seedAdmin(ctx, now); err != nil {
		return err
	}
	if err := seedDishes(ctx, now); err != nil {
		return err
	}
	if err := seedNews(ctx, now); err != nil {
		return err
	}
	if err := seedStores(ctx, now); err != nil {
		return err
	}
	return seedTestimonials(ctx, now)
}

func tableEmpty(ctx context.Context, table string) (bool, error) {
	n, err := db.Table(table).Count(ctx)
	if err != nil {
		return false, err
	}
	return n == 0, nil
}

// seedAdmin ensures the backend admin account exists with the seeded password.
// Re-running the seeder syncs the password and admin flag so local dev stays
// in sync; it never touches other accounts.
func seedAdmin(ctx context.Context, now time.Time) error {
	hashed, err := hash.Make(ctx, "Admin@123")
	if err != nil {
		return err
	}
	exists, err := db.Table("users").Where("email", "=", "admin@admin.com").Exists(ctx)
	if err != nil {
		return err
	}
	if exists {
		_, err = db.Table("users").Where("email", "=", "admin@admin.com").Update(ctx, db.Values{
			"password": hashed, "is_admin": true, "updated_at": now,
		})
		return err
	}
	return db.Table("users").Insert(ctx, db.Values{
		"name":       "Admin",
		"email":      "admin@admin.com",
		"password":   hashed,
		"is_admin":   true,
		"created_at": now,
		"updated_at": now,
	})
}

type dishSeed struct {
	name, desc, img, category, badge string
	price                            int
	sort                             int
}

func seedDishes(ctx context.Context, now time.Time) error {
	empty, err := tableEmpty(ctx, "dishes")
	if err != nil || !empty {
		return err
	}
	dishes := []dishSeed{
		{"紅蝦干貝海陸鍋", "紅蝦干貝 · 鮮味上桌", "dishes/prawn-scallop.png", "hotpot", "人氣", 19900, 1},
		{"剝皮辣椒鍋", "剝皮嫩香 · 甘甜順口", "dishes/chili-pepper.png", "hotpot", "人氣", 17900, 2},
		{"海龍王總匯鍋", "豪華海陸 · 一次滿足", "dishes/seafood-deluxe.png", "hotpot", "人氣", 25900, 3},
		{"起司牛奶鍋", "濃郁奶香 · 超好吃", "dishes/cheese-milk.png", "hotpot", "人氣", 18900, 4},
		{"椒香麻奶鍋", "當麻辣遇上濃郁奶香 · 經典絕配", "dishes/spicy-milk.png", "hotpot", "本月主打", 16900, 5},
		{"冬季限定麻油雞腿鍋", "麻油香 · 暖心暖胃", "dishes/sesame-chicken.png", "hotpot", "", 18900, 6},
		{"汕頭沙茶鍋", "經典沙茶 · 百吃不膩", "dishes/satay.png", "hotpot", "", 14900, 7},
	}
	for _, d := range dishes {
		if err := db.Table("dishes").Insert(ctx, db.Values{
			"name": d.name, "description": d.desc, "image": d.img,
			"price_cents": d.price, "category": d.category, "badge": nullIfEmpty(d.badge),
			"available": true, "sort": d.sort,
			"created_at": now, "updated_at": now,
		}); err != nil {
			return err
		}
	}
	return nil
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

type newsSeed struct {
	title, subtitle, summary, body, img string
	sort                               int
}

func seedNews(ctx context.Context, now time.Time) error {
	empty, err := tableEmpty(ctx, "news")
	if err != nil || !empty {
		return err
	}
	items := []newsSeed{
		{
			"12月限定｜點鍋加購老油條只要 $15", "",
			"12/1～12/31點任一鍋品，即可優惠價$15加購老油條3條。",
			"<p>12/1～12/31 點任一鍋品，即可優惠價 $15 加購老油條 3 條。</p>",
			"news/fried-dough.jpg", 1,
		},
		{
			"冬季限定 麻油雞腿鍋", "點任何鍋品 加購價 $20 / 5 顆鴨肉丸",
			"即日起至 11 月 30 日，點任一鍋品即可以優惠價 $20 元加購鴨肉丸（共 5 顆）。",
			"<p>即日起至 11 月 30 日，點任一鍋品即可以優惠價 $20 元加購鴨肉丸（共 5 顆）。</p>",
			"news/sesame-chicken.jpg", 2,
		},
		{
			"鮮凍野生小卷", "開鍋加購價 一隻 $20 元",
			"活動期間為 10 月 1 日至 10 月 31 日，開鍋即可以 $20 元加購一隻鮮凍野生小卷。",
			"<p>活動期間為 10 月 1 日至 10 月 31 日，開鍋即可以 $20 元加購一隻鮮凍野生小卷。</p>",
			"news/squid.jpg", 3,
		},
		{
			"開學季 超激省", "新學期 · 用美味開啟精彩每一天",
			"呼應開學季推出超值優惠專案，詳見店內公告。",
			"<p>新學期，用美味開啟精彩每一天，詳見店內公告。</p>",
			"news/school.jpg", 4,
		},
		{
			"父親節強檔活動 88元加購白蝦一份 8 隻", "邀爸爸一同享用澎湃好料！",
			"父親節期間，點鍋加 88 元即享白蝦一份（8 隻）。",
			"<p>父親節期間，點鍋加 88 元即享白蝦一份（8 隻）。</p>",
			"news/shrimp.jpg", 5,
		},
	}
	for _, n := range items {
		if err := db.Table("news").Insert(ctx, db.Values{
			"title": n.title, "subtitle": nullIfEmpty(n.subtitle), "summary": n.summary,
			"body": n.body, "image": n.img, "sort": n.sort, "enabled": true,
			"created_at": now, "updated_at": now,
		}); err != nil {
			return err
		}
	}
	return nil
}

type storeSeed struct {
	name, address, phone string
	sort                int
}

func seedStores(ctx context.Context, now time.Time) error {
	empty, err := tableEmpty(ctx, "stores")
	if err != nil || !empty {
		return err
	}
	stores := []storeSeed{
		{"林口仁愛店", "新北市林口區仁愛路二段112號", "(02)8601-1222", 1},
		{"汐止店", "新北市汐止區新台五路一段156號", "(02)2643-5222", 2},
		{"蘆洲中山店", "新北市蘆洲區中山一路81號", "(02)2848-5222", 3},
		{"蘆洲長榮店", "新北市蘆洲區長榮路697號", "(02)2848-0222", 4},
		{"南崁店", "桃園市蘆竹區南上路30號", "(03)3111-5222", 5},
		{"淡大店", "新北市淡水區學府路211-10號", "(02)2625-5222", 6},
		{"土城店", "新北市土城區中央路二段55號", "(02)2270-2222", 7},
	}
	for _, s := range stores {
		if err := db.Table("stores").Insert(ctx, db.Values{
			"name": s.name, "address": s.address, "phone": s.phone,
			"photo":   "stores/" + s.name + ".jpg",
			"maps_url": "https://maps.google.com/?q=" + s.address,
			"fb_url":   "#",
			"sort":     s.sort,
			"created_at": now, "updated_at": now,
		}); err != nil {
			return err
		}
	}
	return nil
}

type testiSeed struct {
	name, body string
	stars      int
	sort       int
}

func seedTestimonials(ctx context.Context, now time.Time) error {
	empty, err := tableEmpty(ctx, "testimonials")
	if err != nil || !empty {
		return err
	}
	items := []testiSeed{
		{"歐拉", "湯頭真的很一口接一口，食材新鮮服務態度也很好，下次還來聚餐。", 5, 1},
		{"Angel", "第一次來吃，整體環境中規中矩，服務人員上菜速度很快不會讓人久等，下次還會再來。", 5, 2},
		{"阿強", "因為離家很近每週都會來吃兩次，常很多人排隊，建議平日來吃不用排，湯頭很合口味。", 5, 3},
	}
	for _, t := range items {
		if err := db.Table("testimonials").Insert(ctx, db.Values{
			"name": t.name, "stars": t.stars, "body": t.body, "sort": t.sort,
			"created_at": now, "updated_at": now,
		}); err != nil {
			return err
		}
	}
	return nil
}
