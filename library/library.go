package library

import ("bufio"; "errors"; "fmt"; "strings")

type Book struct { ID, Title, Author string; IsBorrowed bool }
type Library struct { books map[string]Book }
func NewLibrary() *Library { return &Library{books: make(map[string]Book)} }

func (l *Library) AddBook(b Book) error {
    if _, ok := l.books[b.ID]; ok { return fmt.Errorf("book with ID %s already exists", b.ID) }
    l.books[b.ID] = b; return nil
}
func (l *Library) BorrowBook(id string) error {
    b, ok := l.books[id]
    if !ok { return fmt.Errorf("book %s not found", id) }
    if b.IsBorrowed { return errors.New("already borrowed") }
    b.IsBorrowed = true; l.books[id] = b; return nil
}
func (l *Library) ReturnBook(id string) error {
    b, ok := l.books[id]
    if !ok { return fmt.Errorf("book %s not found", id) }
    if !b.IsBorrowed { return errors.New("not borrowed") }
    b.IsBorrowed = false; l.books[id] = b; return nil
}
func (l *Library) ListAvailableBooks() []Book {
    var out []Book
    for _, b := range l.books { if !b.IsBorrowed { out = append(out, b) } }
    return out
}
func readLine(r *bufio.Reader) string { s, _ := r.ReadString('\n'); return strings.TrimSpace(s) }

func RunMenu(r *bufio.Reader) {
    lib := NewLibrary()
    for {
        fmt.Println("\nLibrary: 1 Add 2 Borrow 3 Return 4 List 0 Back")
        switch readLine(r) {
        case "1":
            fmt.Print("ID: "); id := readLine(r)
            fmt.Print("Title: "); t := readLine(r)
            fmt.Print("Author: "); a := readLine(r)
            if err := lib.AddBook(Book{ID: id, Title: t, Author: a}); err != nil { fmt.Println("Error:", err) } else { fmt.Println("Book added.") }
        case "2":
            fmt.Print("ID: "); if err := lib.BorrowBook(readLine(r)); err != nil { fmt.Println("Error:", err) } else { fmt.Println("Borrowed.") }
        case "3":
            fmt.Print("ID: "); if err := lib.ReturnBook(readLine(r)); err != nil { fmt.Println("Error:", err) } else { fmt.Println("Returned.") }
        case "4":
            for _, b := range lib.ListAvailableBooks() { fmt.Printf("%s: %s (%s)\n", b.ID, b.Title, b.Author) }
        case "0": return
        }
    }
}
