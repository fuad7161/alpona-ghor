package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Category struct {
	ID, Name, NameEn, Note, PriceText, Image, Description string
	Position                                              int
}

type Product struct {
	ID, Name, NameEn, Category string
	Position, Price, OldPrice  int
	Badge                      string
	InStock, Hidden            bool
	Images                     []string // bucket keys; the first is the main photo
	Video, Fabric              string
	Sizes, Colors              []string
	Description                string
	Tags                       []string
	Care                       string
}

type Slide struct {
	ID                                                           int64
	Position                                                     int
	Hidden, Light                                                bool
	Image, Alt                                                   string
	Focus, FocusMobile                                           int
	Kicker, Heading, Script, ButtonText, ButtonLink, ButtonStyle string
}

type DB struct{ *pgxpool.Pool }

func openDB(ctx context.Context, url string) (*DB, error) {
	if url == "" {
		return nil, errors.New("set DATABASE_URL (see .env.example)")
	}
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, errors.New("DATABASE_URL is not a valid address; if the password has special characters, make a new one with only letters and numbers")
	}
	if config.ConnConfig.Port == 6543 {
		return nil, errors.New("DATABASE_URL uses Supabase's transaction pooler (port 6543); copy the Session pooler address (port 5432) instead")
	}
	config.MaxConns = min(config.MaxConns, 8) // Supabase's small plans allow few connections
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}
	db := &DB{pool}
	if err := db.migrate(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("prepare database: %w", err)
	}
	return db, nil
}

// migrate runs each file in migrations/ once, in name order. To change the
// tables later, add a new file such as 002_something.sql; never edit an old one.
func (db *DB) migrate(ctx context.Context) error {
	names, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	slices.Sort(names)
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		// The lock stops two servers starting together from both migrating.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(7203114)`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS migrations (name text PRIMARY KEY)`); err != nil {
			return err
		}
		for _, name := range names {
			tag, err := tx.Exec(ctx, `INSERT INTO migrations VALUES ($1) ON CONFLICT DO NOTHING`, name)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				continue // already done
			}
			sql, err := migrations.ReadFile(name)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		return nil
	})
}

// querier is a database connection or a transaction.
type querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func one[T any](ctx context.Context, q querier, sql string, args ...any) (T, error) {
	rows, _ := q.Query(ctx, sql, args...) // CollectOneRow reports the error
	v, err := pgx.CollectOneRow(rows, pgx.RowToStructByNameLax[T])
	if errors.Is(err, pgx.ErrNoRows) {
		err = errNotFound
	}
	return v, err
}

func many[T any](ctx context.Context, q querier, sql string, args ...any) ([]T, error) {
	rows, _ := q.Query(ctx, sql, args...)
	return pgx.CollectRows(rows, pgx.RowToStructByNameLax[T])
}

// ---------- reading ----------

func (db *DB) Categories(ctx context.Context) ([]Category, error) {
	return many[Category](ctx, db, `SELECT * FROM categories ORDER BY position, id`)
}

func (db *DB) Products(ctx context.Context) ([]Product, error) {
	return many[Product](ctx, db, `SELECT * FROM products ORDER BY position, id`)
}

func (db *DB) Slides(ctx context.Context) ([]Slide, error) {
	return many[Slide](ctx, db, `SELECT * FROM slides ORDER BY position, id`)
}

// Settings returns every setting: the saved value, or the default.
func (db *DB) Settings(ctx context.Context) (map[string]string, error) {
	out := defaultSettings()
	rows, _ := db.Query(ctx, `SELECT key, value FROM settings`)
	var key, value string
	_, err := pgx.ForEachRow(rows, []any{&key, &value}, func() error {
		if _, known := out[key]; known {
			out[key] = value
		}
		return nil
	})
	return out, err
}

// ---------- writing ----------

func saveSetting(ctx context.Context, q querier, key, value string) error {
	_, err := q.Exec(ctx, `INSERT INTO settings VALUES ($1, $2) ON CONFLICT (key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

func insertCategory(ctx context.Context, q querier, c Category) error {
	_, err := q.Exec(ctx, `INSERT INTO categories (id, position, name, name_en, note, price_text, image, description)
		VALUES ($1, (SELECT coalesce(max(position), 0) + 1 FROM categories), $2, $3, $4, $5, $6, $7)`,
		c.ID, c.Name, c.NameEn, c.Note, c.PriceText, c.Image, c.Description)
	return err
}

func updateCategory(ctx context.Context, q querier, c Category) error {
	return changed(q.Exec(ctx, `UPDATE categories SET name=$2, name_en=$3, note=$4, price_text=$5, image=$6, description=$7 WHERE id=$1`,
		c.ID, c.Name, c.NameEn, c.Note, c.PriceText, c.Image, c.Description))
}

// insertProduct adds a product to the end of the shop, or to the start.
func insertProduct(ctx context.Context, q querier, p Product, first bool) error {
	_, err := q.Exec(ctx, `INSERT INTO products (id, position, name, name_en, category, price, old_price, badge, in_stock, hidden,
			images, video, fabric, sizes, colors, description, tags, care)
		VALUES ($1, (SELECT coalesce(CASE WHEN $18 THEN min(position) - 1 ELSE max(position) + 1 END, 0) FROM products),
			$2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)`,
		p.ID, p.Name, p.NameEn, p.Category, p.Price, p.OldPrice, p.Badge, p.InStock, p.Hidden,
		list(p.Images), p.Video, p.Fabric, list(p.Sizes), list(p.Colors), p.Description, list(p.Tags), p.Care, first)
	return err
}

// updateProduct saves the details only. Photos and video are changed separately.
func updateProduct(ctx context.Context, q querier, p Product) error {
	return changed(q.Exec(ctx, `UPDATE products SET name=$2, name_en=$3, category=$4, price=$5, old_price=$6, badge=$7, in_stock=$8,
			hidden=$9, fabric=$10, sizes=$11, colors=$12, description=$13, tags=$14, care=$15 WHERE id=$1`,
		p.ID, p.Name, p.NameEn, p.Category, p.Price, p.OldPrice, p.Badge, p.InStock,
		p.Hidden, p.Fabric, list(p.Sizes), list(p.Colors), p.Description, list(p.Tags), p.Care))
}

func insertSlide(ctx context.Context, q querier, s Slide) error {
	_, err := q.Exec(ctx, `INSERT INTO slides (position, hidden, image, alt, light, focus, focus_mobile, kicker, heading, script, button_text, button_link, button_style)
		VALUES ((SELECT coalesce(max(position), 0) + 1 FROM slides), $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		s.Hidden, s.Image, s.Alt, s.Light, s.Focus, s.FocusMobile, s.Kicker, s.Heading, s.Script, s.ButtonText, s.ButtonLink, s.ButtonStyle)
	return err
}

func updateSlide(ctx context.Context, q querier, s Slide) error {
	return changed(q.Exec(ctx, `UPDATE slides SET hidden=$2, image=$3, alt=$4, light=$5, focus=$6, focus_mobile=$7, kicker=$8, heading=$9,
			script=$10, button_text=$11, button_link=$12, button_style=$13 WHERE id=$1`,
		s.ID, s.Hidden, s.Image, s.Alt, s.Light, s.Focus, s.FocusMobile, s.Kicker, s.Heading, s.Script, s.ButtonText, s.ButtonLink, s.ButtonStyle))
}

// editProductMedia changes a product's photos and video while holding a lock on
// its row, so two uploads finishing together can't undo each other.
func (db *DB) editProductMedia(ctx context.Context, id string, edit func(*Product) error) (Product, error) {
	var p Product
	err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) (err error) {
		if p, err = one[Product](ctx, tx, `SELECT * FROM products WHERE id=$1 FOR UPDATE`, id); err != nil {
			return err
		}
		if err = edit(&p); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE products SET images=$2, video=$3 WHERE id=$1`, id, list(p.Images), p.Video)
		return err
	})
	return p, err
}

// move changes the order of a row: "top", "up" or "down". table is always a
// fixed name from our own code, never user input.
func (db *DB) move(ctx context.Context, table, id, dir string) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		rows, _ := tx.Query(ctx, `SELECT id::text FROM `+table+` ORDER BY position, id FOR UPDATE`)
		ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		from := slices.Index(ids, id)
		if from < 0 {
			return errNotFound
		}
		to := map[string]int{"top": 0, "up": max(0, from-1), "down": min(len(ids)-1, from+1)}[dir]
		ids = slices.Insert(slices.Delete(ids, from, from+1), to, id)
		_, err = tx.Exec(ctx, `UPDATE `+table+` t SET position = o.n FROM unnest($1::text[]) WITH ORDINALITY o(id, n) WHERE t.id::text = o.id`, ids)
		return err
	})
}

// ---------- helpers ----------

// changed turns "no row was updated" into errNotFound.
func changed(tag pgconn.CommandTag, err error) error {
	if err == nil && tag.RowsAffected() == 0 {
		return errNotFound
	}
	return err
}

// list avoids sending NULL for an empty list.
func list(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

func pgCode(err error) string {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return pg.Code
	}
	return ""
}

const (
	codeDuplicate  = "23505"
	codeForeignKey = "23503"
)
