package main

import "fmt"

func main() {
    fruits := [3]string{"Mango", "Apple", "Orange"}

    // Access and modify
    fmt.Println("First fruit:", fruits[0])
    fruits[2] = "Grapes"

    // Print entire array
    fmt.Println("Updated fruits:", fruits)

    // Length
    fmt.Println("Total fruits:", len(fruits))

    // Loop through array using index
    fmt.Println("\nLoop using index:")
    for i := 0; i < len(fruits); i++ {
        fmt.Println(i, "→", fruits[i])
    }

    // Loop using range
    fmt.Println("\nLoop using range:")
    for index, value := range fruits {
        fmt.Println(index, "→", value)
    }

    // Copy array
    copyFruits := fruits
    copyFruits[0] = "Banana"
    fmt.Println("\nOriginal array:", fruits)
    fmt.Println("Copied array:", copyFruits)

    // Multi-dimensional array
    matrix := [2][3]int{
        {1, 2, 3},
        {4, 5, 6},
    }
    fmt.Println("\nMatrix:", matrix)
    fmt.Println("matrix[1][2] =", matrix[1][2])

    var arr2 [5]int 
    arr2 =  [5]int{1,2,3,4,5}


    var arr []int
    arr = []int{12,23,4,44,4}
    arr = append(arr,13,3)



    fmt.Println(arr2)
    fmt.Println(cap(arr))


    nums := []int{23,23,4,4,3}
    fmt.Println(cap(nums))

    nums = append(nums, 4)

    fmt.Println(len(nums))
    fmt.Println(cap(nums))
    fmt.Println(nums)

       s := []int{1, 2, 3}

    for i := 4; i <= 10; i++ {
        s = append(s, i)
        fmt.Println(s, "len =", len(s), "cap =", cap(s))
    }

    arr := make([]int, 0,100)

    fmt.Println(arr)






    


}
