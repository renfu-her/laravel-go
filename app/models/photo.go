package models

import "strings"

// Stand-in photographs (Wikimedia Commons, licensed; each listed in the
// build report). They fill dish slots until the client supplies real
// photographs. A stored image counts as real only when it is an absolute
// URL/path or an uploaded file; the legacy seeded paths (dishes/*.png,
// news/*.jpg, stores/*.jpg) have no files behind them, so they fall back.
//
// Kept after a full-size look (sharp, no readable third-party name or logo,
// no face as staff or customer); dropped candidates: a half-eaten table
// (f117819758), a duplicate of f117819763 (f141566488), a shirt with readable
// text (f129871474), a blurred frame (f8533093), an udon bowl, not a pot
// (f145411986), and a frame with a restaurant logo on the glass (f112389890).
var dishStandins = []string{
	"/img/photo-f146624771.webp", // sliced meat and seafood plates beside the pot
	"/img/photo-f117819763.webp", // divided pot, broth and mushrooms close up
	"/img/photo-f100258386.webp", // mushroom and chicken pot on a wood table
	"/img/photo-f130145636.webp", // pot with vegetable and seafood plates
	"/img/photo-f65341867.webp",  // bright pot of vegetables and tofu
	"/img/photo-f155392618.webp", // pot and sliced beef at the table (hero)
}

func isRealImage(p string) bool {
	return strings.HasPrefix(p, "/") || strings.HasPrefix(p, "http") ||
		strings.HasPrefix(p, "uploads/") || strings.HasPrefix(p, "storage/")
}

func pickStandin(list []string, i int) string {
	if len(list) == 0 {
		return ""
	}
	return list[i%len(list)]
}

// DishImageURL returns the dish's real image when it has one, else the
// stand-in for its position.
func DishImageURL(img *string, i int) string {
	if img != nil && isRealImage(*img) {
		return *img
	}
	return pickStandin(dishStandins, i)
}

// NewsImageURL returns the news item's real image when it has one, else
// the stand-in for its ID. Seeded news rows carry legacy paths
// (news/*.jpg) with no files behind them, like the seeded dishes.
func NewsImageURL(img *string, id int64) string {
	if img != nil && isRealImage(*img) {
		return *img
	}
	return pickStandin(dishStandins, int(id))
}

// DishImageSource is "client" for a real stored image, else "stand-in";
// templates print it as data-source on the <img>.
func DishImageSource(img *string) string {
	if img != nil && isRealImage(*img) {
		return "client"
	}
	return "stand-in"
}
