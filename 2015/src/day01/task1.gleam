import gleam/int
import gleam/io
import gleam/result
import pocket_watch
import simplifile

const path: String = "inputs/day01/input.txt"

fn task1() -> Nil {
  let result =
    simplifile.read(path)
    |> result.lazy_unwrap(fn() { panic as { "Failed to read " <> path } })
    |> find_final_floor(0)
    |> int.to_string

  io.println(result)
}

fn find_final_floor(input: String, acc: Int) -> Int {
  case input {
    "" -> acc
    "(" <> rest -> find_final_floor(rest, acc + 1)
    ")" <> rest -> find_final_floor(rest, acc - 1)
    _ -> panic as "unexpected character"
  }
}

pub fn main() -> Nil {
  use <- pocket_watch.callback(fn(elapsed) { io.println("Done in " <> elapsed) })
  task1()
}
