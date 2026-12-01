package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// The admin CRUD pages are generated from this config, so adding a new
// editable thing means adding one Entity here (and its table in database.go).

type Option struct{ Value, Label string }

type Field struct {
	Name     string
	Label    string
	Type     string // text, textarea, date, time, number, select, checkbox, url
	Required bool
	Options  []Option
	Default  string // "today" is replaced with the current date
	Help     string
}

type Entity struct {
	Slug     string
	Title    string // plural, for menus
	Singular string
	Table    string
	OrderBy  string
	Fields   []Field
	ListCols []string
}

func (e Entity) ListFields() []Field {
	var out []Field
	for _, c := range e.ListCols {
		for _, f := range e.Fields {
			if f.Name == c {
				out = append(out, f)
			}
		}
	}
	return out
}

func dirOptions() []Option {
	return []Option{
		{"math", "Математика"}, {"programming", "Програмування"},
		{"science", "Наука"}, {"reading", "Читання"},
	}
}

func weekdayOptions() []Option {
	var out []Option
	for i := 1; i <= 7; i++ {
		out = append(out, Option{strconv.Itoa(i), weekdays[i]})
	}
	return out
}

var entities = []Entity{
	{
		Slug: "classes", Title: "Заняття", Singular: "заняття", Table: "classes",
		OrderBy:  "weekday, start_time",
		ListCols: []string{"title", "direction", "grade", "weekday", "start_time", "teacher", "active"},
		Fields: []Field{
			{Name: "title", Label: "Назва", Type: "text", Required: true},
			{Name: "direction", Label: "Тип заняття", Type: "select", Options: dirOptions(), Required: true},
			{Name: "grade", Label: "Клас", Type: "text", Required: true, Help: "Наприклад: 3–4 клас"},
			{Name: "teacher", Label: "Викладач", Type: "text", Required: true},
			{Name: "weekday", Label: "День тижня", Type: "select", Options: weekdayOptions(), Required: true, Default: "6"},
			{Name: "start_time", Label: "Початок", Type: "time", Required: true, Default: "10:00"},
			{Name: "end_time", Label: "Кінець", Type: "time", Required: true, Default: "11:30"},
			{Name: "format", Label: "Де проходить", Type: "select", Required: true, Default: "offline", Help: "Офлайн: вул. Наукова, 7Г, м. Львів", Options: []Option{
				{"offline", "Офлайн (вул. Наукова, 7Г, м. Львів)"}, {"online", "Онлайн"}}},
			{Name: "description", Label: "Опис", Type: "textarea"},
			{Name: "capacity", Label: "Кількість місць", Type: "number", Help: "0 — без обмеження", Default: "0"},
			{Name: "active", Label: "Показувати на сайті та приймати записи", Type: "checkbox", Default: "1"},
		},
	},
	{
		Slug: "news", Title: "Оголошення", Singular: "оголошення", Table: "news",
		OrderBy:  "published_at DESC, id DESC",
		ListCols: []string{"title", "published_at", "published"},
		Fields: []Field{
			{Name: "title", Label: "Заголовок", Type: "text", Required: true},
			{Name: "body", Label: "Текст", Type: "textarea", Required: true, Help: "Порожній рядок розділяє абзаци"},
			{Name: "published_at", Label: "Дата", Type: "date", Required: true, Default: "today"},
			{Name: "published", Label: "Опубліковано", Type: "checkbox", Default: "1"},
		},
	},
	{
		Slug: "events", Title: "Події", Singular: "подію", Table: "events",
		OrderBy:  "starts_at DESC",
		ListCols: []string{"title", "starts_at", "location"},
		Fields: []Field{
			{Name: "title", Label: "Назва", Type: "text", Required: true},
			{Name: "description", Label: "Опис", Type: "textarea"},
			{Name: "starts_at", Label: "Дата", Type: "date", Required: true, Default: "today"},
			{Name: "location", Label: "Місце", Type: "text"},
			{Name: "link", Label: "Посилання", Type: "url", Help: "Необов’язково, має починатися з https://"},
		},
	},
	{
		Slug: "teachers", Title: "Вчителі та випускники", Singular: "людину", Table: "teachers",
		OrderBy:  "kind, sort_order, name",
		ListCols: []string{"name", "role", "kind"},
		Fields: []Field{
			{Name: "name", Label: "Ім’я", Type: "text", Required: true},
			{Name: "kind", Label: "Хто це", Type: "select", Required: true, Default: "teacher", Options: []Option{
				{"teacher", "Вчитель"}, {"graduate", "Випускник"}}},
			{Name: "role", Label: "Роль", Type: "text", Help: "Наприклад: викладач математики"},
			{Name: "bio", Label: "Про людину", Type: "textarea"},
			{Name: "sort_order", Label: "Порядок", Type: "number", Default: "0", Help: "Менше число — вище в списку"},
		},
	},
	{
		Slug: "achievements", Title: "Досягнення", Singular: "досягнення", Table: "achievements",
		OrderBy:  "year DESC, id DESC",
		ListCols: []string{"title", "person", "year"},
		Fields: []Field{
			{Name: "title", Label: "Назва", Type: "text", Required: true},
			{Name: "person", Label: "Хто (учень або команда)", Type: "text"},
			{Name: "year", Label: "Рік", Type: "number", Default: "0"},
			{Name: "description", Label: "Опис", Type: "textarea"},
		},
	},
}

func findEntity(slug string) (Entity, bool) {
	for _, e := range entities {
		if e.Slug == slug {
			return e, true
		}
	}
	return Entity{}, false
}

// Row is one database row as strings, plus the cells shown in the table.
type Row struct {
	ID    int64
	Vals  map[string]string
	Cells []string
}

func (a *App) listRows(e Entity) ([]Row, error) {
	cols := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		cols[i] = f.Name
	}
	// Table and column names come from the static config above, never from users.
	q := "SELECT id, " + strings.Join(cols, ", ") + " FROM " + e.Table + " ORDER BY " + e.OrderBy
	rows, err := a.Store.DB.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Row
	for rows.Next() {
		var id int64
		raw := make([]sql.NullString, len(cols))
		dest := make([]any, 0, len(cols)+1)
		dest = append(dest, &id)
		for i := range raw {
			dest = append(dest, &raw[i])
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		r := Row{ID: id, Vals: map[string]string{}}
		for i, f := range e.Fields {
			r.Vals[f.Name] = raw[i].String
		}
		for _, f := range e.ListFields() {
			r.Cells = append(r.Cells, cellText(f, r.Vals[f.Name]))
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func cellText(f Field, v string) string {
	switch f.Type {
	case "select":
		for _, o := range f.Options {
			if o.Value == v {
				return o.Label
			}
		}
	case "checkbox":
		if v == "1" {
			return "так"
		}
		return "ні"
	case "textarea":
		r := []rune(v)
		if len(r) > 80 {
			return string(r[:80]) + "…"
		}
	}
	return v
}

func (a *App) defaults(e Entity) map[string]string {
	vals := map[string]string{}
	for _, f := range e.Fields {
		d := f.Default
		if d == "today" {
			d = a.Store.Today()
		}
		vals[f.Name] = d
	}
	return vals
}

func (a *App) entityData(e Entity, vals map[string]string, editID int64, problems []string, r *http.Request) (map[string]any, error) {
	rows, err := a.listRows(e)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"Entity":     e,
		"Entities":   entities,
		"Rows":       rows,
		"ListFields": e.ListFields(),
		"Vals":       vals,
		"EditID":     editID,
		"Problems":   problems,
		"Saved":      r.URL.Query().Get("ok") == "1",
	}, nil
}

func (a *App) adminEntityPage(w http.ResponseWriter, r *http.Request) {
	e, ok := findEntity(r.PathValue("slug"))
	if !ok {
		a.notFound(w, r)
		return
	}
	vals := a.defaults(e)
	var editID int64
	if id, err := strconv.ParseInt(r.URL.Query().Get("edit"), 10, 64); err == nil {
		rows, err := a.listRows(e)
		if err != nil {
			a.serverError(w, r, err)
			return
		}
		for _, row := range rows {
			if row.ID == id {
				vals, editID = row.Vals, id
			}
		}
	}
	data, err := a.entityData(e, vals, editID, nil, r)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.render(w, r, http.StatusOK, "admin/entity", data)
}

func (a *App) adminEntitySave(w http.ResponseWriter, r *http.Request) {
	e, ok := findEntity(r.PathValue("slug"))
	if !ok {
		a.notFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Некоректна форма", http.StatusBadRequest)
		return
	}
	editID, _ := strconv.ParseInt(r.PostFormValue("id"), 10, 64)

	vals := map[string]string{}
	args := make([]any, 0, len(e.Fields)+1)
	var problems []string

	for _, f := range e.Fields {
		v := strings.TrimSpace(r.PostFormValue(f.Name))
		if f.Type == "checkbox" {
			if r.PostFormValue(f.Name) == "on" {
				v = "1"
			} else {
				v = "0"
			}
		}
		vals[f.Name] = v

		if v == "" && f.Required {
			problems = append(problems, "Поле «"+f.Label+"» обов’язкове.")
			continue
		}
		max := 300
		if f.Type == "textarea" {
			max = 8000
		}
		if utf8.RuneCountInString(v) > max {
			problems = append(problems, "Поле «"+f.Label+"» задовге.")
			continue
		}

		switch f.Type {
		case "number":
			n := 0
			if v != "" {
				var err error
				n, err = strconv.Atoi(v)
				if err != nil || n < 0 || n > 100000 {
					problems = append(problems, "Поле «"+f.Label+"» має бути числом від 0.")
				}
			}
			args = append(args, n)
		case "date":
			if _, err := time.Parse("2006-01-02", v); err != nil {
				problems = append(problems, "Поле «"+f.Label+"»: оберіть дату.")
			}
			args = append(args, v)
		case "time":
			if _, err := time.Parse("15:04", v); err != nil {
				problems = append(problems, "Поле «"+f.Label+"»: вкажіть час, наприклад 10:00.")
			}
			args = append(args, v)
		case "url":
			if v != "" && !strings.HasPrefix(v, "https://") && !strings.HasPrefix(v, "http://") {
				problems = append(problems, "Посилання має починатися з https://")
			}
			args = append(args, v)
		case "select":
			valid := false
			for _, o := range f.Options {
				if o.Value == v {
					valid = true
				}
			}
			if !valid {
				problems = append(problems, "Поле «"+f.Label+"»: оберіть значення зі списку.")
			}
			if f.Name == "weekday" {
				n, _ := strconv.Atoi(v)
				args = append(args, n)
			} else {
				args = append(args, v)
			}
		case "checkbox":
			n := 0
			if v == "1" {
				n = 1
			}
			args = append(args, n)
		default:
			args = append(args, v)
		}
	}

	if len(problems) > 0 {
		data, err := a.entityData(e, vals, editID, problems, r)
		if err != nil {
			a.serverError(w, r, err)
			return
		}
		a.render(w, r, http.StatusUnprocessableEntity, "admin/entity", data)
		return
	}

	names := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		names[i] = f.Name
	}

	var err error
	if editID > 0 {
		sets := make([]string, len(names))
		for i, n := range names {
			sets[i] = n + " = ?"
		}
		args = append(args, editID)
		_, err = a.Store.DB.Exec("UPDATE "+e.Table+" SET "+strings.Join(sets, ", ")+" WHERE id = ?", args...)
	} else {
		marks := strings.TrimSuffix(strings.Repeat("?, ", len(names)), ", ")
		_, err = a.Store.DB.Exec("INSERT INTO "+e.Table+" ("+strings.Join(names, ", ")+") VALUES ("+marks+")", args...)
	}
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/e/"+e.Slug+"?ok=1", http.StatusSeeOther)
}

func (a *App) adminEntityDelete(w http.ResponseWriter, r *http.Request) {
	e, ok := findEntity(r.PathValue("slug"))
	if !ok {
		a.notFound(w, r)
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		a.notFound(w, r)
		return
	}
	if e.Table == "classes" {
		// Keep history tidy: remove sign-ups for the class before deleting it.
		if _, err := a.Store.DB.Exec("DELETE FROM child_classes WHERE class_id = ?", id); err != nil {
			a.serverError(w, r, err)
			return
		}
	}
	if _, err := a.Store.DB.Exec("DELETE FROM "+e.Table+" WHERE id = ?", id); err != nil {
		a.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/e/"+e.Slug+"?ok=1", http.StatusSeeOther)
}
