package main

import (
    "bufio"; "fmt"; "os"; "strings"
    "github.com/astnali-hue/assignment1/bank"
    "github.com/astnali-hue/assignment1/company"
    "github.com/astnali-hue/assignment1/library"
    "github.com/astnali-hue/assignment1/shapes"
)

func main() {
    rd := bufio.NewReader(os.Stdin)
    for {
        fmt.Println("\n1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit")
        fmt.Print("> ")
        l, _ := rd.ReadString('\n')
        switch strings.TrimSpace(l) {
        case "1": library.RunMenu(rd)
        case "2": shapes.RunDemo()
        case "3": company.RunMenu(rd)
        case "4": bank.RunMenu(rd)
        case "0": return
        }
    }
}
