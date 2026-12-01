package handlers

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"

	"github.com/vlayar265/Math_Madness_Club/internal/auth"
)

// adminOnly redirects to the login page unless the session cookie is valid.
// Every POST must also carry a valid CSRF token.
func (a *App) adminOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !a.Auth.LoggedIn(r) {
			http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
			return
		}
		if r.Method == http.MethodPost && !a.Auth.CheckCSRF(r) {
			http.Error(w, "Недійсний токен форми. Оновіть сторінку.", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func (a *App) adminLoginForm(w http.ResponseWriter, r *http.Request) {
	if a.Auth.LoggedIn(r) {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	a.render(w, r, http.StatusOK, "admin/login", map[string]any{"Disabled": !a.Auth.Enabled()})
}

func (a *App) adminLogin(w http.ResponseWriter, r *http.Request) {
	if !a.loginLimit.Allow(auth.ClientIP(r)) {
		a.render(w, r, http.StatusTooManyRequests, "admin/login", map[string]any{
			"Error": "Забагато спроб входу. Зачекайте 15 хвилин.",
		})
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Некоректна форма", http.StatusBadRequest)
		return
	}
	if !a.Auth.CheckPassword(r.PostFormValue("password")) {
		a.render(w, r, http.StatusUnauthorized, "admin/login", map[string]any{
			"Error":    "Невірний пароль.",
			"Disabled": !a.Auth.Enabled(),
		})
		return
	}
	a.Auth.Start(w)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (a *App) adminLogout(w http.ResponseWriter, r *http.Request) {
	a.Auth.End(w)
	http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
}

func (a *App) adminDashboard(w http.ResponseWriter, r *http.Request) {
	stats, err := a.Store.Stats()
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	regs, err := a.Store.Registrations(200)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.render(w, r, http.StatusOK, "admin/dashboard", map[string]any{
		"Stats":    stats,
		"Regs":     regs,
		"Entities": entities,
		"Deleted":  r.URL.Query().Get("deleted") == "1",
	})
}

func (a *App) adminDeleteRegistration(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		a.notFound(w, r)
		return
	}
	if err := a.Store.DeleteRegistration(r.Context(), id); err != nil {
		a.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin?deleted=1", http.StatusSeeOther)
}

// csvSafe stops spreadsheet formula injection (cells starting with = + - @).
func csvSafe(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

func (a *App) adminCSV(w http.ResponseWriter, r *http.Request) {
	regs, err := a.Store.Registrations(100000)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="registrations.csv"`)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte("\xEF\xBB\xBF")) // BOM so Excel reads Ukrainian correctly

	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"Дата", "Батьки", "Email", "Телефон", "Дитина", "Вік", "Школа", "Клас", "Заняття", "Коментар"})
	for _, reg := range regs {
		for _, c := range reg.Children {
			_ = cw.Write([]string{
				reg.CreatedAt,
				csvSafe(reg.ParentFirst + " " + reg.ParentLast),
				csvSafe(reg.Email),
				csvSafe(reg.Phone),
				csvSafe(c.FirstName + " " + c.LastName),
				strconv.Itoa(c.Age),
				csvSafe(c.School),
				csvSafe(c.Grade),
				csvSafe(strings.Join(c.Classes, "; ")),
				csvSafe(reg.Comment),
			})
		}
	}
	cw.Flush()
}
