package handlers

import (
	"errors"
	"log"
	"net/http"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/vlayar265/Math_Madness_Club/internal/auth"
	"github.com/vlayar265/Math_Madness_Club/internal/store"
)

const maxChildren = 6

var phoneRe = regexp.MustCompile(`^[+0-9()\s-]{9,20}$`)

type ChildForm struct {
	First, Last, Age, School, Grade string
	ClassIDs                        []int64
}

type RegForm struct {
	ParentFirst, ParentLast, Email, Phone, Comment string
	Consent                                        bool
	Children                                       []ChildForm
}

// ChildCtx is what the "childBlock" template receives.
type ChildCtx struct {
	Idx, Num string
	Form     ChildForm
	Classes  []store.Class
}

func (c ChildCtx) Has(id int64) bool {
	for _, x := range c.Form.ClassIDs {
		if x == id {
			return true
		}
	}
	return false
}

func (a *App) registerForm(w http.ResponseWriter, r *http.Request) {
	classes, err := a.Store.Classes(true)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	form := RegForm{Children: []ChildForm{{}}}
	// /register?class=3 pre-selects a class (used by the "Записатися" buttons).
	if id, err := strconv.ParseInt(r.URL.Query().Get("class"), 10, 64); err == nil {
		form.Children[0].ClassIDs = []int64{id}
	}
	a.render(w, r, http.StatusOK, "register", map[string]any{
		"Form":    form,
		"Classes": classes,
	})
}

func (a *App) registerSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Некоректна форма", http.StatusBadRequest)
		return
	}
	// Honeypot: real people never see or fill this field.
	if r.PostFormValue("website") != "" {
		http.Redirect(w, r, "/register/success", http.StatusSeeOther)
		return
	}
	if !a.regLimit.Allow(auth.ClientIP(r)) {
		http.Error(w, "Забагато спроб. Спробуйте за годину або напишіть нам.", http.StatusTooManyRequests)
		return
	}

	form, reg, problems := parseRegistration(r)

	if len(problems) == 0 {
		err := a.Store.CreateRegistration(r.Context(), reg)
		switch {
		case err == nil:
			http.Redirect(w, r, "/register/success", http.StatusSeeOther)
			return
		case errors.Is(err, store.ErrClassFull):
			problems = append(problems, "Вибачте, на одне із занять щойно закінчилися місця. Оберіть інше заняття.")
		case errors.Is(err, store.ErrNoClass):
			problems = append(problems, "Одне з обраних занять більше недоступне. Оновіть сторінку та оберіть знову.")
		default:
			log.Printf("create registration: %v", err)
			a.serverError(w, r, err)
			return
		}
	}

	classes, err := a.Store.Classes(true)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.render(w, r, http.StatusUnprocessableEntity, "register", map[string]any{
		"Form":     form,
		"Classes":  classes,
		"Problems": problems,
	})
}

func (a *App) registerSuccess(w http.ResponseWriter, r *http.Request) {
	a.render(w, r, http.StatusOK, "register_success", nil)
}

func tooLong(s string, n int) bool { return utf8.RuneCountInString(s) > n }

func parseRegistration(r *http.Request) (RegForm, store.NewRegistration, []string) {
	f := RegForm{
		ParentFirst: strings.TrimSpace(r.PostFormValue("parent_first_name")),
		ParentLast:  strings.TrimSpace(r.PostFormValue("parent_last_name")),
		Email:       strings.TrimSpace(r.PostFormValue("parent_email")),
		Phone:       strings.TrimSpace(r.PostFormValue("parent_phone")),
		Comment:     strings.TrimSpace(r.PostFormValue("comment")),
		Consent:     r.PostFormValue("consent") == "on",
	}
	var problems []string

	if f.ParentFirst == "" || f.ParentLast == "" {
		problems = append(problems, "Вкажіть ім’я та прізвище одного з батьків.")
	}
	if tooLong(f.ParentFirst, 80) || tooLong(f.ParentLast, 80) {
		problems = append(problems, "Ім’я та прізвище не можуть бути довшими за 80 символів.")
	}
	if addr, err := mail.ParseAddress(f.Email); err != nil || addr.Address != f.Email || tooLong(f.Email, 120) {
		problems = append(problems, "Перевірте email: він має виглядати як name@example.com.")
	}
	if !phoneRe.MatchString(f.Phone) {
		problems = append(problems, "Перевірте номер телефону, наприклад +380 67 123 45 67.")
	}
	if tooLong(f.Comment, 1000) {
		problems = append(problems, "Коментар не може бути довшим за 1000 символів.")
	}
	if !f.Consent {
		problems = append(problems, "Потрібна згода на обробку персональних даних.")
	}

	// Children: fields are named child_first_name_0, child_first_name_1, ...
	// Removed blocks leave gaps, so absent indexes are skipped.
	count, _ := strconv.Atoi(r.PostFormValue("child_count"))
	if count < 1 {
		count = 1
	}
	if count > maxChildren+10 {
		count = maxChildren + 10
	}

	reg := store.NewRegistration{
		ParentFirst: f.ParentFirst, ParentLast: f.ParentLast,
		Email: f.Email, Phone: f.Phone, Comment: f.Comment,
	}

	for i := 0; i < count; i++ {
		is := strconv.Itoa(i)
		if _, present := r.PostForm["child_first_name_"+is]; !present {
			continue
		}
		c := ChildForm{
			First:  strings.TrimSpace(r.PostFormValue("child_first_name_" + is)),
			Last:   strings.TrimSpace(r.PostFormValue("child_last_name_" + is)),
			Age:    strings.TrimSpace(r.PostFormValue("child_age_" + is)),
			School: strings.TrimSpace(r.PostFormValue("child_school_" + is)),
			Grade:  strings.TrimSpace(r.PostFormValue("child_grade_" + is)),
		}
		for _, v := range r.PostForm["child_classes_"+is] {
			if id, err := strconv.ParseInt(v, 10, 64); err == nil {
				c.ClassIDs = append(c.ClassIDs, id)
			}
		}
		f.Children = append(f.Children, c)

		n := len(f.Children)
		age, err := strconv.Atoi(c.Age)
		switch {
		case c.First == "" || c.Last == "":
			problems = append(problems, "Дитина "+strconv.Itoa(n)+": вкажіть ім’я та прізвище.")
		case tooLong(c.First, 80) || tooLong(c.Last, 80) || tooLong(c.School, 120) || tooLong(c.Grade, 20):
			problems = append(problems, "Дитина "+strconv.Itoa(n)+": одне з полів задовге.")
		case err != nil || age < 3 || age > 25:
			problems = append(problems, "Дитина "+strconv.Itoa(n)+": вік має бути від 3 до 25 років.")
		}

		reg.Children = append(reg.Children, store.NewChild{
			FirstName: c.First, LastName: c.Last, Age: age,
			School: c.School, Grade: c.Grade, ClassIDs: c.ClassIDs,
		})
	}

	if len(f.Children) == 0 {
		f.Children = []ChildForm{{}}
		problems = append(problems, "Додайте хоча б одну дитину.")
	}
	if len(f.Children) > maxChildren {
		problems = append(problems, "За одну заявку можна записати не більше "+strconv.Itoa(maxChildren)+" дітей.")
	}
	return f, reg, problems
}
