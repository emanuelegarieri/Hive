package mylist

import (
	"slices"
	"testing"
)

func TestNext(t *testing.T) {
	var l List

	a := l.PushBack("A")
	b := l.PushBack("B")
	c := l.PushBack("C")

	cases := []struct {
		line string
		from *Element
		want *Element
	}{
		{line: "A to B", from: a, want: b},
		{line: "B to C", from: b, want: c},
		{line: "C to nil", from: c, want: nil},
	}

	for _, mycase := range cases {
		got := mycase.from.Next()

		if got != mycase.want {
			t.Errorf("%s: got %p, want %p", mycase.line, got, mycase.want)
		}
	}
}

func TestNew(t *testing.T) {
	l := New()

	if l == nil {
		t.Fatal("New returned nil")
	}

	if l.Len() != 0 {
		t.Errorf("Len got %d, want 0", l.Len())
	}
}

func TestInit(t *testing.T) {
	cases := []struct {
		name  string
		input []string
	}{
		{name: "zero value", input: nil},
		{name: "one element", input: []string{"A"}},
		{name: "multiple elements", input: []string{"A", "B", "C"}},
	}

	for _, mycase := range cases {
		var l List

		for _, value := range mycase.input {
			l.PushBack(value)
		}

		l.Init()

		if l.Len() != 0 {
			t.Errorf("%s: Len got %d, want 0", mycase.name, l.Len())
		}

		if l.Front() != nil {
			t.Errorf("%s: Front got %v, want nil", mycase.name, l.Front())
		}

		if l.root.next != &l.root || l.root.prev != &l.root {
			t.Errorf("%s: root is not linked to itself", mycase.name)
		}
	}
}

func TestLen(t *testing.T) {
	cases := []struct {
		name  string
		input []string
		want  int
	}{
		{name: "empty", input: nil, want: 0},
		{name: "one element", input: []string{"A"}, want: 1},
		{name: "multiple elements", input: []string{"A", "B", "C"}, want: 3},
	}

	for _, mycase := range cases {
		var l List

		for _, value := range mycase.input {
			l.PushBack(value)
		}

		if got := l.Len(); got != mycase.want {
			t.Errorf("%s: got %d, want %d", mycase.name, got, mycase.want)
		}
	}
}

func TestFront(t *testing.T) {
	cases := []struct {
		name    string
		input   []string
		want    string
		wantNil bool
	}{
		{name: "empty", input: nil, wantNil: true},
		{name: "one element", input: []string{"A"}, want: "A"},
		{name: "multiple elements", input: []string{"A", "B", "C"}, want: "A"},
	}

	for _, mycase := range cases {
		var l List

		for _, value := range mycase.input {
			l.PushBack(value)
		}

		got := l.Front()

		if mycase.wantNil {
			if got != nil {
				t.Errorf("%s: got %v, want nil", mycase.name, got.Value)
			}
			continue
		}

		if got == nil || got.Value != mycase.want {
			t.Errorf("%s: got %v, want %s", mycase.name, got, mycase.want)
		}
	}
}

func TestPushBack(t *testing.T) {
	cases := []struct {
		name  string
		input []string
	}{
		{name: "zero value", input: nil},
		{name: "one element", input: []string{"A"}},
		{name: "multiple elements", input: []string{"A", "B", "C"}},
	}

	for _, mycase := range cases {
		var l List

		for _, value := range mycase.input {
			l.PushBack(value)
		}

		if l.Len() != len(mycase.input) {
			t.Errorf("%s: Len got %d, want %d", mycase.name, l.Len(), len(mycase.input))
		}

		var got []string

		for e := l.Front(); e != nil; e = e.Next() {
			got = append(got, e.Value.(string))
		}

		if !slices.Equal(got, mycase.input) {
			t.Errorf("%s: got %v, want %v", mycase.name, got, mycase.input)
		}
	}
}

func TestInsertAfter(t *testing.T) {
	cases := []struct {
		name      string
		input     []string
		value     string
		markIndex int
		foreign   bool
		want      []string
		wantNil   bool
	}{
		{
			name:      "after first",
			input:     []string{"A", "B", "C"},
			value:     "X",
			markIndex: 0,
			want:      []string{"A", "X", "B", "C"},
		},
		{
			name:      "after last",
			input:     []string{"A", "B", "C"},
			value:     "X",
			markIndex: 2,
			want:      []string{"A", "B", "C", "X"},
		},
		{
			name:    "foreign mark",
			input:   []string{"A", "B"},
			value:   "X",
			foreign: true,
			want:    []string{"A", "B"},
			wantNil: true,
		},
	}

	for _, mycase := range cases {
		var l List
		var elements []*Element

		for _, value := range mycase.input {
			elements = append(elements, l.PushBack(value))
		}

		var mark *Element

		if mycase.foreign {
			var other List
			mark = other.PushBack("foreign")
		} else {
			mark = elements[mycase.markIndex]
		}

		inserted := l.InsertAfter(mycase.value, mark)

		if (inserted == nil) != mycase.wantNil {
			t.Errorf("%s: unexpected returned element", mycase.name)
		}

		var got []string

		for e := l.Front(); e != nil; e = e.Next() {
			got = append(got, e.Value.(string))
		}

		if !slices.Equal(got, mycase.want) {
			t.Errorf("%s: got %v, want %v", mycase.name, got, mycase.want)
		}

		if l.Len() != len(mycase.want) {
			t.Errorf("%s: Len got %d, want %d", mycase.name, l.Len(), len(mycase.want))
		}
	}
}

func TestRemove(t *testing.T) {
	cases := []struct {
		name        string
		input       []string
		removeIndex int
		foreign     bool
		want        []string
		wantValue   string
	}{
		{
			name:        "remove first",
			input:       []string{"A", "B", "C"},
			removeIndex: 0,
			want:        []string{"B", "C"},
			wantValue:   "A",
		},
		{
			name:        "remove middle",
			input:       []string{"A", "B", "C"},
			removeIndex: 1,
			want:        []string{"A", "C"},
			wantValue:   "B",
		},
		{
			name:        "remove last",
			input:       []string{"A", "B", "C"},
			removeIndex: 2,
			want:        []string{"A", "B"},
			wantValue:   "C",
		},
		{
			name:        "remove only element",
			input:       []string{"A"},
			removeIndex: 0,
			want:        []string{},
			wantValue:   "A",
		},
		{
			name:      "foreign element",
			input:     []string{"A", "B"},
			foreign:   true,
			want:      []string{"A", "B"},
			wantValue: "X",
		},
	}

	for _, mycase := range cases {
		var l List
		var elements []*Element

		for _, value := range mycase.input {
			elements = append(elements, l.PushBack(value))
		}

		var target *Element

		if mycase.foreign {
			var other List
			target = other.PushBack("X")
		} else {
			target = elements[mycase.removeIndex]
		}

		removedValue := l.Remove(target)

		if removedValue != mycase.wantValue {
			t.Errorf("%s: returned %v, want %s", mycase.name, removedValue, mycase.wantValue)
		}

		var got []string

		for e := l.Front(); e != nil; e = e.Next() {
			got = append(got, e.Value.(string))
		}

		if !slices.Equal(got, mycase.want) {
			t.Errorf("%s: got %v, want %v", mycase.name, got, mycase.want)
		}

		if l.Len() != len(mycase.want) {
			t.Errorf("%s: Len got %d, want %d", mycase.name, l.Len(), len(mycase.want))
		}
	}
}
