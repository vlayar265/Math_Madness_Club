package handlers

import (
	"github.com/vlayar265/Math_Madness_Club/internal/store"
	"html/template"
	"strconv"
	"strings"
	"time"
)

var weekdays = map[int]string{
	1: "Понеділок", 2: "Вівторок", 3: "Середа", 4: "Четвер",
	5: "П’ятниця", 6: "Субота", 7: "Неділя",
}

var weekdaysShort = map[int]string{
	1: "Пн", 2: "Вт", 3: "Ср", 4: "Чт", 5: "Пт", 6: "Сб", 7: "Нд",
}

var monthsGen = []string{
	"січня", "лютого", "березня", "квітня", "травня", "червня",
	"липня", "серпня", "вересня", "жовтня", "листопада", "грудня",
}

var monthsShort = []string{
	"січ", "лют", "бер", "кві", "тра", "чер",
	"лип", "сер", "вер", "жов", "лис", "гру",
}

// direction key -> label and CSS colour class
var directions = map[string][2]string{
	"math":        {"Математика", "yellow"},
	"programming": {"Програмування", "red"},
	"science":     {"Наука", "green"},
	"reading":     {"Читання", "ink"},
}

var formats = map[string]string{
	"offline": "Офлайн",
	"online":  "Онлайн",
}

// ClubAddress is where offline classes take place.
const ClubAddress = "вул. Наукова, 7Г, м. Львів"

func parseDate(s string) (time.Time, bool) {
	t, err := time.Parse("2006-01-02", s)
	return t, err == nil
}

func funcMap() template.FuncMap {
	return template.FuncMap{
		"address": func() string { return ClubAddress },
		"tel": func(s string) template.URL {
			var b strings.Builder
			for _, r := range s {
				if r == '+' || (r >= '0' && r <= '9') {
					b.WriteRune(r)
				}
			}
			return template.URL("tel:" + b.String())
		},
		// where a class happens: the club address or online
		"place": func(format string) string {
			if format == "online" {
				return "Онлайн"
			}
			return ClubAddress
		},
		"weekday":      func(n int) string { return weekdays[n] },
		"weekdayShort": func(n int) string { return weekdaysShort[n] },
		"dirLabel": func(k string) string {
			if d, ok := directions[k]; ok {
				return d[0]
			}
			return k
		},
		"dirColor": func(k string) string {
			if d, ok := directions[k]; ok {
				return d[1]
			}
			return "ink"
		},
		"formatLabel": func(k string) string {
			if f, ok := formats[k]; ok {
				return f
			}
			return k
		},
		// 2026-12-05 -> "5 грудня 2026"
		"ukDate": func(s string) string {
			t, ok := parseDate(s)
			if !ok {
				return s
			}
			return strconv.Itoa(t.Day()) + " " + monthsGen[t.Month()-1] + " " + strconv.Itoa(t.Year())
		},
		"day": func(s string) string {
			t, ok := parseDate(s)
			if !ok {
				return ""
			}
			return strconv.Itoa(t.Day())
		},
		"monthShort": func(s string) string {
			t, ok := parseDate(s)
			if !ok {
				return ""
			}
			return monthsShort[t.Month()-1]
		},
		// Splits a text on blank lines so it can be shown as <p> tags (safe: still escaped).
		"paragraphs": func(s string) []string {
			s = strings.ReplaceAll(s, "\r\n", "\n")
			var out []string
			for _, p := range strings.Split(s, "\n\n") {
				if p = strings.TrimSpace(p); p != "" {
					out = append(out, p)
				}
			}
			return out
		},
		"excerpt": func(s string, n int) string {
			r := []rune(strings.TrimSpace(s))
			if len(r) <= n {
				return string(r)
			}
			return strings.TrimSpace(string(r[:n])) + "…"
		},
		"childCtx": func(i int, f ChildForm, classes []store.Class) ChildCtx {
			c := ChildCtx{Idx: "__i__", Num: "__n__", Form: f, Classes: classes}
			if i >= 0 {
				c.Idx = strconv.Itoa(i)
				c.Num = strconv.Itoa(i + 1)
			}
			return c
		},
		"blankChild": func() ChildForm { return ChildForm{} },
	}
}
