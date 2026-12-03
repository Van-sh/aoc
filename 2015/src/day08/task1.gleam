import gleam/bit_array
import gleam/int
import gleam/io
import gleam/list
import gleam/result
import gleam/string
import pocket_watch
import simplifile

const path: String = "inputs/day08/input.txt"

fn task1() -> Nil {
  let result =
    simplifile.read(path)
    |> result.lazy_unwrap(fn() { panic as { "Failed to read " <> path } })
    |> string.trim
    |> string.split("\n")
    |> list.map(bit_array.from_string)
    |> list.fold(#(0, 0), count_characters)
    |> fn(counts) { counts.0 - counts.1 }
    |> int.to_string

  io.println(result)
}

fn count_characters(acc: #(Int, Int), line: BitArray) -> #(Int, Int) {
  case line {
    <<"\"", rest_line:bits>> -> count_characters(#(acc.0 + 1, acc.1), rest_line)
    <<"\\", "\\", rest_line:bits>> ->
      count_characters(#(acc.0 + 2, acc.1 + 1), rest_line)
    <<"\\", "\"", rest_line:bits>> ->
      count_characters(#(acc.0 + 2, acc.1 + 1), rest_line)
    <<"\\", "x", _, _, rest_line:bits>> ->
      count_characters(#(acc.0 + 4, acc.1 + 1), rest_line)
    <<_, rest_line:bits>> ->
      count_characters(#(acc.0 + 1, acc.1 + 1), rest_line)
    _ -> acc
  }
}

pub fn main() -> Nil {
  use <- pocket_watch.callback(fn(elapsed) { io.println("Done in " <> elapsed) })
  task1()
}
