package db

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/greboid/todo/internal/models"
)

func TestGetDetail(t *testing.T) {
	ctx := context.Background()
	d := openTestDB(t)
	bid := mustBoard(t, d)
	create := func(title string, parent *int64) int64 {
		t.Helper()
		todo, err := d.Create(ctx, models.CreateTodo{BoardID: &bid, Title: title, ParentID: parent, Labels: []string{title}})
		if err != nil {
			t.Fatalf("create %q: %v", title, err)
		}
		return todo.ID
	}
	root := create("root", nil)
	mid := create("mid", &root)
	self := create("self", &mid)
	childA := create("a", &self)
	childB := create("b", &self)
	create("grandchild", &childA)
	create("sibling", &mid)
	create("unrelated", nil)

	first := 0
	if _, err := d.Move(ctx, childB, models.MoveTodo{Position: &first}); err != nil {
		t.Fatalf("move: %v", err)
	}
	if _, err := d.SetCompleted(ctx, childA, true); err != nil {
		t.Fatalf("complete: %v", err)
	}

	got, err := d.GetDetail(ctx, self)
	if err != nil {
		t.Fatalf("get detail: %v", err)
	}
	ids := func(ts []models.Todo) []int64 {
		var out []int64
		for _, todo := range ts {
			out = append(out, todo.ID)
		}
		return out
	}
	if got.Todo.ID != self {
		t.Errorf("todo = %d, want %d", got.Todo.ID, self)
	}
	if want := []int64{root, mid}; !slices.Equal(ids(got.Parents), want) {
		t.Errorf("parents = %v, want %v", ids(got.Parents), want)
	}
	if want := []int64{childB, childA}; !slices.Equal(ids(got.Children), want) {
		t.Fatalf("children = %v, want %v", ids(got.Children), want)
	}
	if !slices.Equal(got.Children[0].Labels, []string{"b"}) {
		t.Errorf("child labels = %v, want [b]", got.Children[0].Labels)
	}

	if _, err := d.GetDetail(ctx, 9999); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing todo: err = %v, want ErrNotFound", err)
	}
}
