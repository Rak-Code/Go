package main

import "fmt"

var globalVar = "I'm global" // Accessible everywhere

func main() {
    localVar := "I'm local"

    fmt.Println(globalVar) // ✅ OK
    fmt.Println(localVar)  // ✅ OK

    if true {
        innerVar := "I'm inside if"
        fmt.Println(innerVar) // ✅ OK
    }

    // fmt.Println(innerVar) ❌ ERROR: undefined
}

func anotherFunc() {
    fmt.Println(globalVar) // ✅ OK
    // fmt.Println(localVar) ❌ ERROR: not visible here
}
