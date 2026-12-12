package work

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Table is the in-memory copy of one company table inside a transaction. Rows are loaded,
// changed by the rules, and only what differs from the loaded copy is written back.
type Table[T any] struct {
	name string
	Rows []*T
	orig map[uuid.UUID]T
}

type column struct {
	name  string
	index int
	date  bool
}

func columns[T any]() []column {
	t := reflect.TypeFor[T]()
	var out []column
	for i := range t.NumField() {
		f := t.Field(i)
		if name := f.Tag.Get("db"); name != "" && name != "-" {
			out = append(out, column{name: name, index: i, date: f.Tag.Get("t") == "date"})
		}
	}
	return out
}

func rowID[T any](row *T) uuid.UUID {
	return reflect.ValueOf(row).Elem().FieldByName("ID").Interface().(uuid.UUID)
}

// Select reads rows of table. tail is the part after FROM (WHERE, ORDER BY, LIMIT).
func Select[T any](ctx context.Context, tx pgx.Tx, table, tail string, args ...any) ([]*T, error) {
	var list []string
	for _, c := range columns[T]() {
		if c.date {
			list = append(list, fmt.Sprintf("COALESCE(%s::text,'') AS %s", c.name, c.name))
		} else {
			list = append(list, c.name)
		}
	}
	rows, err := tx.Query(ctx, "SELECT "+strings.Join(list, ", ")+" FROM "+table+" "+tail, args...)
	if err != nil {
		return nil, fmt.Errorf("work: select %s: %w", table, err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByNameLax[T])
	if err != nil {
		return nil, fmt.Errorf("work: scan %s: %w", table, err)
	}
	return out, nil
}

// Upsert inserts or updates one row by id. company_id always comes from the transaction.
func Upsert[T any](ctx context.Context, tx pgx.Tx, table string, row *T) error {
	v := reflect.ValueOf(row).Elem()
	names, values, sets, args := []string{"company_id"}, []string{"app_company_id()"}, []string{}, []any{}
	for _, c := range columns[T]() {
		field := v.Field(c.index)
		// A nil slice would be written as NULL.
		if field.Kind() == reflect.Slice && field.IsNil() {
			field.Set(reflect.MakeSlice(field.Type(), 0, 0))
		}
		args = append(args, field.Interface())
		p := fmt.Sprintf("$%d", len(args))
		if c.date {
			p = "NULLIF(" + p + "::text,'')::date"
		}
		names, values = append(names, c.name), append(values, p)
		if c.name != "id" && c.name != "created_at" {
			sets = append(sets, c.name+" = EXCLUDED."+c.name)
		}
	}
	q := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) ON CONFLICT (id) DO UPDATE SET %s",
		table, strings.Join(names, ", "), strings.Join(values, ", "), strings.Join(sets, ", "))
	_, err := tx.Exec(ctx, q, args...)
	return err
}

func (t *Table[T]) load(ctx context.Context, tx pgx.Tx, name, tail string) error {
	rows, err := Select[T](ctx, tx, name, tail)
	if err != nil {
		return err
	}
	t.name, t.Rows, t.orig = name, rows, make(map[uuid.UUID]T, len(rows))
	for _, r := range rows {
		t.orig[rowID(r)] = clone(r)
	}
	return nil
}

// clone copies a row, including its slices, so later edits are detected.
func clone[T any](r *T) T {
	out := *r
	v := reflect.ValueOf(&out).Elem()
	for i := range v.NumField() {
		f := v.Field(i)
		if f.Kind() == reflect.Slice && !f.IsNil() && f.CanSet() {
			c := reflect.MakeSlice(f.Type(), f.Len(), f.Len())
			reflect.Copy(c, f)
			f.Set(c)
		}
	}
	return out
}

func (t *Table[T]) Get(id uuid.UUID) *T {
	for _, r := range t.Rows {
		if rowID(r) == id {
			return r
		}
	}
	return nil
}

// Original is the row as loaded, or nil for a new row.
func (t *Table[T]) Original(r *T) *T {
	if o, ok := t.orig[rowID(r)]; ok {
		return &o
	}
	return nil
}

func (t *Table[T]) Changed(r *T) bool {
	o := t.Original(r)
	return o == nil || !reflect.DeepEqual(*o, *r)
}

func (t *Table[T]) Add(r *T) { t.Rows = append(t.Rows, r) }

func (t *Table[T]) Remove(id uuid.UUID) {
	for i, r := range t.Rows {
		if rowID(r) == id {
			t.Rows = append(t.Rows[:i], t.Rows[i+1:]...)
			return
		}
	}
}

func (t *Table[T]) save(ctx context.Context, tx pgx.Tx) error {
	for _, r := range t.Rows {
		if t.Changed(r) {
			if err := Upsert(ctx, tx, t.name, r); err != nil {
				return err
			}
		}
	}
	return nil
}

func (t *Table[T]) deleteRemoved(ctx context.Context, tx pgx.Tx) error {
	present := make(map[uuid.UUID]bool, len(t.Rows))
	for _, r := range t.Rows {
		present[rowID(r)] = true
	}
	for id := range t.orig {
		if !present[id] {
			if _, err := tx.Exec(ctx, "DELETE FROM "+t.name+" WHERE id = $1", id); err != nil {
				return err
			}
		}
	}
	return nil
}
