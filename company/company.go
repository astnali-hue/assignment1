package company

import ("bufio"; "fmt"; "strconv"; "strings")

type Employee interface { GetDetails() string }
type FullTimeEmployee struct { ID uint64; Name string; MonthlySalary float64 }
func (e FullTimeEmployee) GetDetails() string { return fmt.Sprintf("[FT] #%d %s %.2f", e.ID, e.Name, e.MonthlySalary) }

type PartTimeEmployee struct { ID uint64; Name string; HourlyRate, HoursWorked float64 }
func (e PartTimeEmployee) GetDetails() string { return fmt.Sprintf("[PT] #%d %s %.2f", e.ID, e.Name, e.HourlyRate*e.HoursWorked) }

type Company struct { employees map[uint64]Employee }
func NewCompany() *Company { return &Company{employees: make(map[uint64]Employee)} }
func (c *Company) AddEmployee(id uint64, e Employee) error {
    if _, ok := c.employees[id]; ok { return fmt.Errorf("employee %d exists", id) }
    c.employees[id] = e; return nil
}
func (c *Company) ListEmployees() {
    for _, e := range c.employees { fmt.Println(e.GetDetails()) }
}
func line(r *bufio.Reader) string { s, _ := r.ReadString('\n'); return strings.TrimSpace(s) }
func RunMenu(r *bufio.Reader) {
    c := NewCompany()
    for {
        fmt.Println("\nCompany: 1 Full-time 2 Part-time 3 List 0 Back")
        switch line(r) {
        case "1":
            fmt.Print("ID: "); id, _ := strconv.ParseUint(line(r), 10, 64)
            fmt.Print("Name: "); n := line(r)
            fmt.Print("Salary: "); sal, _ := strconv.ParseFloat(line(r), 64)
            if err := c.AddEmployee(id, FullTimeEmployee{id, n, sal}); err != nil { fmt.Println("Error:", err) }
        case "2":
            fmt.Print("ID: "); id, _ := strconv.ParseUint(line(r), 10, 64)
            fmt.Print("Name: "); n := line(r)
            fmt.Print("Rate: "); rt, _ := strconv.ParseFloat(line(r), 64)
            fmt.Print("Hours: "); hr, _ := strconv.ParseFloat(line(r), 64)
            if err := c.AddEmployee(id, PartTimeEmployee{id, n, rt, hr}); err != nil { fmt.Println("Error:", err) }
        case "3": c.ListEmployees()
        case "0": return
        }
    }
}
