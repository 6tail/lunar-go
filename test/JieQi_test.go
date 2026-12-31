package test

import (
	"github.com/6tail/lunar-go/calendar"
	"testing"
)

func TestCurrentJieQiTime(t *testing.T) {
	for _, tc := range []struct {
		solar *calendar.Solar
		key   string
		name  string
		jie   bool
	}{
		{calendar.NewSolarFromYmd(2012, 9, 7), "白露", "白露", true},
		{calendar.NewSolar(2021, 12, 21, 23, 59, 59), "DONG_ZHI", "冬至", false},
	} {
		lunar := tc.solar.GetLunar()
		want := lunar.GetJieQiTable()[tc.key].ToYmdHms()
		term, other := lunar.GetCurrentJie(), lunar.GetCurrentQi()
		if !tc.jie {
			term, other = other, term
		}
		if other != nil {
			t.Errorf("%s: unexpected term %s", tc.name, other.GetName())
		}
		for _, got := range []*calendar.JieQi{lunar.GetCurrentJieQi(), term} {
			if got == nil || got.GetName() != tc.name {
				t.Errorf("expected %s, got %v", tc.name, got)
			} else if actual := got.GetSolar().ToYmdHms(); actual != want {
				t.Errorf("%s: expected %s, got %s", tc.name, want, actual)
			}
		}
	}
}

func TestNoCurrentJieQi(t *testing.T) {
	lunar := calendar.NewSolarFromYmd(2021, 12, 22).GetLunar()
	if lunar.GetCurrentJieQi() != nil || lunar.GetCurrentJie() != nil || lunar.GetCurrentQi() != nil {
		t.Error("expected no solar term on the day after the winter solstice")
	}
}

func TestJieQi7(t *testing.T) {
	lunar := calendar.NewLunarFromYmd(2012, 9, 1)
	excepted := "2012-09-07 13:29:01"
	got := lunar.GetJieQiTable()["白露"].ToYmdHms()
	if excepted != got {
		t.Errorf("excepted: %v, got: %v", excepted, got)
	}
}

func TestJieQi8(t *testing.T) {
	lunar := calendar.NewLunarFromYmd(2050, 12, 1)
	excepted := "2050-12-07 06:41:54"
	got := lunar.GetJieQiTable()["DA_XUE"].ToYmdHms()
	if excepted != got {
		t.Errorf("excepted: %v, got: %v", excepted, got)
	}
}

func TestJieQi9(t *testing.T) {
	solar := calendar.NewSolarFromYmd(2021, 12, 21)
	lunar := solar.GetLunar()
	excepted := "冬至"
	got := lunar.GetJieQi()
	if excepted != got {
		t.Errorf("excepted: %v, got: %v", excepted, got)
	}

	excepted = ""
	got = lunar.GetJie()
	if excepted != got {
		t.Errorf("excepted: %v, got: %v", excepted, got)
	}

	excepted = "冬至"
	got = lunar.GetQi()
	if excepted != got {
		t.Errorf("excepted: %v, got: %v", excepted, got)
	}
}
