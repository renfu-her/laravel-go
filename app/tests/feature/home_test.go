package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheHomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertViewIs("home").
		AssertSee("暖心鍋物").
		AssertSee("紅蝦干貝海陸鍋").
		AssertSee("12月限定").
		AssertSee("林口仁愛店").
		AssertSee("歐拉")
}
