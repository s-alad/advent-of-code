let rec read ic =
    match input_line ic with
    | line -> line :: read ic
    | exception End_of_file -> []

let lines = List.map int_of_string (read (open_in "1.txt"))

type f = int * int
type fx = f list

let frequency (lst: int list) : fx = 
    let aux l i = 
        match List.assoc_opt i l with
        | Some count -> (i, count + 1) :: List.remove_assoc i l
        | None -> (i, 1) :: l
    in
    List.fold_left aux [] lst


let p l = List.fold_left (fun acc (num, _) -> acc * num) 1 (List.take 3 l)

let () =
    let frequencies = frequency lines in
    let s = List.sort (fun (_, c1) (_, c2) -> compare c2 c1) frequencies in
    Printf.printf "%d\n%d\n" (p s) (p (List.rev s))