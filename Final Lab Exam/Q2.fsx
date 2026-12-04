let numbers = [1; 2; 3; 4; 5; 6]

let doubled = List.map (fun x -> x * 2) numbers
let even = List.filter (fun x -> x % 2 = 0) numbers

let sum = List.fold (fun acc x -> acc + x) 0 numbers

let multiply x y = x * y
let triple = multiply 3
let tripled = List.map triple [1; 2; 3]

let oddSquares =
    numbers
    |> List.filter (fun x -> x % 2 <> 0)
    |> List.map (fun x -> x * x)

printfn "Doubled: %A" doubled
printfn "Even: %A" even
printfn "Sum: %d" sum
printfn "Tripled: %A" tripled
printfn "Odd Squares: %A" oddSquares