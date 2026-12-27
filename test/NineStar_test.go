package test

import (
	"github.com/6tail/lunar-go/calendar"
	"testing"
)

func TestNineStar1(t *testing.T) {
	lunar := calendar.NewSolarFromYmd(1985, 2, 19).GetLunar()
	excepted := "六"
	got := lunar.GetYearNineStar().GetNumber()
	if excepted != got {
		t.Errorf("excepted: %v, got: %v", excepted, got)
	}
}

func TestNineStar2(t *testing.T) {
	lunar := calendar.NewLunarFromYmd(2022, 1, 1)
	excepted := "六白金开阳"
	got := lunar.GetYearNineStar().String()
	if excepted != got {
		t.Errorf("excepted: %v, got: %v", excepted, got)
	}
}

func TestNineStar3(t *testing.T) {
	lunar := calendar.NewLunarFromYmd(2033, 1, 1)
	excepted := "四绿木天权"
	got := lunar.GetYearNineStar().String()
	if excepted != got {
		t.Errorf("excepted: %v, got: %v", excepted, got)
	}
}

func TestNineStarAfterDongZhi(t *testing.T) {
	cases := [][]interface{}{
		{2024, 12, 20, 0, "九紫火隐元"},
		{2024, 12, 21, 0, "四绿木天权"},
		{2024, 12, 23, 0, "一白水天枢"},
		{2024, 12, 23, 2, "二黑土天璇"},
		{2025, 1, 1, 0, "一白水天枢"},
	}
	for _, c := range cases {
		got := calendar.NewSolar(c[0].(int), c[1].(int), c[2].(int), c[3].(int), 0, 0).GetLunar().GetTime().GetNineStar().String()
		if c[4].(string) != got {
			t.Errorf("%v-%v-%v %v时: excepted: %v, got: %v", c[0], c[1], c[2], c[3], c[4], got)
		}
	}
}
