package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type Store struct {
	DB  *sql.DB
	Loc *time.Location
}

func New(db *sql.DB, loc *time.Location) *Store { return &Store{DB: db, Loc: loc} }

// Today returns the current date in Lviv/Kyiv time as YYYY-MM-DD.
func (s *Store) Today() string { return time.Now().In(s.Loc).Format("2006-01-02") }

var (
	ErrClassFull = errors.New("class is full")
	ErrNoClass   = errors.New("class not found or not active")
)

// ---------- models ----------

type Class struct {
	ID          int64
	Title       string
	Direction   string
	Grade       string
	Weekday     int
	StartTime   string
	EndTime     string
	Format      string
	Location    string
	Teacher     string
	Description string
	Capacity    int
	Active      bool
	Taken       int
}

func (c Class) Full() bool { return c.Capacity > 0 && c.Taken >= c.Capacity }
func (c Class) Left() int {
	if c.Capacity == 0 {
		return -1
	}
	if l := c.Capacity - c.Taken; l > 0 {
		return l
	}
	return 0
}

type NewsItem struct {
	ID          int64
	Title       string
	Body        string
	PublishedAt string
	Published   bool
}

type Event struct {
	ID          int64
	Title       string
	Description string
	StartsAt    string
	Location    string
	Link        string
}

type Teacher struct {
	ID    int64
	Name  string
	Role  string
	Bio   string
	Kind  string
	Order int
}

type Achievement struct {
	ID          int64
	Title       string
	Description string
	Year        int
	Person      string
}

// ---------- classes ----------

const classSelect = `
SELECT c.id, c.title, c.direction, c.grade, c.weekday, c.start_time, c.end_time,
       c.format, c.location, c.teacher, c.description, c.capacity, c.active,
       (SELECT COUNT(*) FROM child_classes cc WHERE cc.class_id = c.id)
FROM classes c`

func scanClasses(rows *sql.Rows) ([]Class, error) {
	defer rows.Close()
	var out []Class
	for rows.Next() {
		var c Class
		var active int
		if err := rows.Scan(&c.ID, &c.Title, &c.Direction, &c.Grade, &c.Weekday,
			&c.StartTime, &c.EndTime, &c.Format, &c.Location, &c.Teacher,
			&c.Description, &c.Capacity, &active, &c.Taken); err != nil {
			return nil, err
		}
		c.Active = active == 1
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) Classes(onlyActive bool) ([]Class, error) {
	q := classSelect
	if onlyActive {
		q += " WHERE c.active = 1"
	}
	q += " ORDER BY c.weekday, c.start_time, c.title"
	rows, err := s.DB.Query(q)
	if err != nil {
		return nil, err
	}
	return scanClasses(rows)
}

// ---------- news ----------

func (s *Store) News(limit int) ([]NewsItem, error) {
	rows, err := s.DB.Query(`
		SELECT id, title, body, published_at, published
		FROM news WHERE published = 1
		ORDER BY published_at DESC, id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []NewsItem
	for rows.Next() {
		var n NewsItem
		var p int
		if err := rows.Scan(&n.ID, &n.Title, &n.Body, &n.PublishedAt, &p); err != nil {
			return nil, err
		}
		n.Published = p == 1
		out = append(out, n)
	}
	return out, rows.Err()
}

// NewsItem returns sql.ErrNoRows if the item does not exist or is hidden.
func (s *Store) NewsItem(id int64) (NewsItem, error) {
	var n NewsItem
	var p int
	err := s.DB.QueryRow(`
		SELECT id, title, body, published_at, published
		FROM news WHERE id = ? AND published = 1`, id).
		Scan(&n.ID, &n.Title, &n.Body, &n.PublishedAt, &p)
	n.Published = p == 1
	return n, err
}

// ---------- events ----------

func (s *Store) events(where, order string, limit int) ([]Event, error) {
	rows, err := s.DB.Query(`
		SELECT id, title, description, starts_at, location, link
		FROM events WHERE `+where+` ORDER BY `+order+` LIMIT ?`, s.Today(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.ID, &e.Title, &e.Description, &e.StartsAt, &e.Location, &e.Link); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) UpcomingEvents(limit int) ([]Event, error) {
	return s.events("starts_at >= ?", "starts_at ASC", limit)
}

func (s *Store) PastEvents(limit int) ([]Event, error) {
	return s.events("starts_at < ?", "starts_at DESC", limit)
}

// ---------- teachers & achievements ----------

func (s *Store) Teachers(kind string) ([]Teacher, error) {
	rows, err := s.DB.Query(`
		SELECT id, name, role, bio, kind, sort_order
		FROM teachers WHERE kind = ? ORDER BY sort_order, name`, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Teacher
	for rows.Next() {
		var t Teacher
		if err := rows.Scan(&t.ID, &t.Name, &t.Role, &t.Bio, &t.Kind, &t.Order); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) Achievements() ([]Achievement, error) {
	rows, err := s.DB.Query(`
		SELECT id, title, description, year, person
		FROM achievements ORDER BY year DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Achievement
	for rows.Next() {
		var a Achievement
		if err := rows.Scan(&a.ID, &a.Title, &a.Description, &a.Year, &a.Person); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// ---------- registrations ----------

type NewChild struct {
	FirstName, LastName string
	Age                 int
	School, Grade       string
	ClassIDs            []int64
}

type NewRegistration struct {
	ParentFirst, ParentLast, Email, Phone string
	Comment                               string
	Children                              []NewChild
}

// CreateRegistration saves parent + children + chosen classes in one transaction.
// The first INSERT takes SQLite's write lock, so the seat checks below cannot race.
func (s *Store) CreateRegistration(ctx context.Context, in NewRegistration) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx,
		`INSERT INTO registrations (comment, consent) VALUES (?, 1)`, in.Comment)
	if err != nil {
		return err
	}
	regID, err := res.LastInsertId()
	if err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO parents (registration_id, first_name, last_name, email, phone)
		VALUES (?, ?, ?, ?, ?)`,
		regID, in.ParentFirst, in.ParentLast, in.Email, in.Phone); err != nil {
		return err
	}

	for _, ch := range in.Children {
		cres, err := tx.ExecContext(ctx, `
			INSERT INTO children (registration_id, first_name, last_name, age, school, grade)
			VALUES (?, ?, ?, ?, ?, ?)`,
			regID, ch.FirstName, ch.LastName, ch.Age, ch.School, ch.Grade)
		if err != nil {
			return err
		}
		childID, err := cres.LastInsertId()
		if err != nil {
			return err
		}

		seen := map[int64]bool{}
		for _, classID := range ch.ClassIDs {
			if seen[classID] {
				continue
			}
			seen[classID] = true

			var capacity, active, taken int
			err := tx.QueryRowContext(ctx, `
				SELECT capacity, active,
				       (SELECT COUNT(*) FROM child_classes WHERE class_id = c.id)
				FROM classes c WHERE c.id = ?`, classID).Scan(&capacity, &active, &taken)
			if errors.Is(err, sql.ErrNoRows) || (err == nil && active != 1) {
				return ErrNoClass
			}
			if err != nil {
				return err
			}
			if capacity > 0 && taken >= capacity {
				return ErrClassFull
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO child_classes (child_id, class_id) VALUES (?, ?)`,
				childID, classID); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

type RegChild struct {
	ID        int64
	FirstName string
	LastName  string
	Age       int
	School    string
	Grade     string
	Classes   []string
}

type Registration struct {
	ID          int64
	CreatedAt   string
	Comment     string
	ParentFirst string
	ParentLast  string
	Email       string
	Phone       string
	Children    []RegChild
}

// Registrations returns the newest registrations with children and class titles.
func (s *Store) Registrations(limit int) ([]Registration, error) {
	rows, err := s.DB.Query(`
		SELECT r.id, strftime('%Y-%m-%d %H:%M', r.created_at), COALESCE(r.comment, ''),
		       p.first_name, p.last_name, p.email, p.phone
		FROM registrations r JOIN parents p ON p.registration_id = r.id
		ORDER BY r.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	var regs []Registration
	index := map[int64]int{}
	for rows.Next() {
		var r Registration
		var created sql.NullString
		if err := rows.Scan(&r.ID, &created, &r.Comment, &r.ParentFirst, &r.ParentLast, &r.Email, &r.Phone); err != nil {
			rows.Close()
			return nil, err
		}
		r.CreatedAt = created.String
		index[r.ID] = len(regs)
		regs = append(regs, r)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	if len(regs) == 0 {
		return regs, nil
	}

	// children
	crows, err := s.DB.Query(`
		SELECT id, registration_id, first_name, last_name, age,
		       COALESCE(school, ''), COALESCE(grade, '')
		FROM children ORDER BY id`)
	if err != nil {
		return nil, err
	}
	childPos := map[int64][2]int{} // child id -> [registration index, child index]
	for crows.Next() {
		var c RegChild
		var regID int64
		if err := crows.Scan(&c.ID, &regID, &c.FirstName, &c.LastName, &c.Age, &c.School, &c.Grade); err != nil {
			crows.Close()
			return nil, err
		}
		ri, ok := index[regID]
		if !ok {
			continue
		}
		regs[ri].Children = append(regs[ri].Children, c)
		childPos[c.ID] = [2]int{ri, len(regs[ri].Children) - 1}
	}
	if err := crows.Err(); err != nil {
		crows.Close()
		return nil, err
	}
	crows.Close()

	// classes per child
	lrows, err := s.DB.Query(`
		SELECT cc.child_id, c.title
		FROM child_classes cc JOIN classes c ON c.id = cc.class_id
		ORDER BY c.weekday, c.start_time`)
	if err != nil {
		return nil, err
	}
	defer lrows.Close()
	for lrows.Next() {
		var childID int64
		var title string
		if err := lrows.Scan(&childID, &title); err != nil {
			return nil, err
		}
		if pos, ok := childPos[childID]; ok {
			ch := &regs[pos[0]].Children[pos[1]]
			ch.Classes = append(ch.Classes, title)
		}
	}
	return regs, lrows.Err()
}

func (s *Store) DeleteRegistration(ctx context.Context, id int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmts := []string{
		`DELETE FROM child_classes WHERE child_id IN (SELECT id FROM children WHERE registration_id = ?)`,
		`DELETE FROM children WHERE registration_id = ?`,
		`DELETE FROM parents WHERE registration_id = ?`,
		`DELETE FROM registrations WHERE id = ?`,
	}
	for _, q := range stmts {
		if _, err := tx.ExecContext(ctx, q, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type Stats struct {
	Registrations int
	Children      int
	Classes       int
	News          int
}

func (s *Store) Stats() (Stats, error) {
	var st Stats
	err := s.DB.QueryRow(`
		SELECT (SELECT COUNT(*) FROM registrations),
		       (SELECT COUNT(*) FROM children),
		       (SELECT COUNT(*) FROM classes WHERE active = 1),
		       (SELECT COUNT(*) FROM news)`).
		Scan(&st.Registrations, &st.Children, &st.Classes, &st.News)
	return st, err
}
