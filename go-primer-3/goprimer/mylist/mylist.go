package mylist

// Each element has a previous, a next to what list it belongs and what is its value
type Element struct {
	next  *Element
	prev  *Element
	list  *List
	Value any
}

// The list itself has the elements and also a length
type List struct {
	root Element
	len  int
}

func (e *Element) Next() *Element {
	// if the next element does not exist, return nil
	if e.list == nil || e.next == &e.list.root {
		return nil
	}
	// otherwise it goes to the next element
	return e.next
}

func New() *List {
	// Memory is allocated to l
	l := new(List)
	// Then it's initialized
	l.Init()
	// And it returs
	return l
}

func (l *List) Init() *List {
	// next points to root itself because the list is empty
	l.root.next = &l.root
	// prev also points to root itself
	l.root.prev = &l.root
	// Init may also reset an existing list
	l.len = 0
	// I send it back
	return l
}

func (l *List) Len() int {
	return l.len
}

// It returns nil if l is empty or the first element
func (l *List) Front() *Element {
	// It the next element is the root itself (so it's empty) return nil
	if l.root.next == &l.root {
		return nil
	}
	// otherwise give me the first
	return l.root.next
}

func (l *List) PushBack(v any) *Element {

	// if l is not initialized, do it
	if l.root.next == nil {
		l.Init()
	}
	// v becomes the Value of an Element e belonging to the list l
	e := Element{Value: v, list: l}
	// Hey, I need to have a prev and a next in order to be connected! My prev is was the old last
	e.prev = l.root.prev
	// my next is the root
	e.next = &l.root
	// and I am the next of the old last
	l.root.prev.next = &e
	// and the previous of the root, aka the last
	l.root.prev = &e
	// and yes, yes, the length is one more
	l.len += 1
	// I give back where e is in memory
	return &e
}

func (l *List) InsertAfter(v any, mark *Element) *Element {
	// mark.list and l are *List pointers: do they point to the same list?
	if mark.list != l {
		return nil
	}
	e := Element{Value: v, list: l}

	// behind me there is mark
	e.prev = mark
	// gino is the one that was after mark
	gino := mark.next
	// and now he is the one after me
	e.next = gino
	// the one before gino is me
	gino.prev = &e
	// and I am the one after mark
	mark.next = &e
	// now the line is longer of 1
	l.len++

	// where am I?
	return &e
}

func (l *List) Remove(e *Element) any {
	// mark.list and l are *List pointers: do they point to the same list?
	if e.list != l {
		return e.Value
	}
	// mario was before me
	mario := e.prev
	// gino is the one after me
	gino := e.next
	// gino is now the one afte mario
	mario.next = gino
	// the one after gino is mario
	gino.prev = mario
	// I am a free soul
	e.next, e.prev, e.list = nil, nil, nil
	// now the line is shorter of 1
	l.len--

	return e.Value
}
