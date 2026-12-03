import gleam/bit_array
import gleam/crypto
import gleam/int
import gleam/io
import gleam/result
import pocket_watch
import simplifile

const path: String = "inputs/day04/input.txt"

fn task2() -> Nil {
  let result =
    simplifile.read(path)
    |> result.lazy_unwrap(fn() { panic as { "Failed to read " <> path } })
    |> find_result(1)
    |> int.to_string

  io.println(result)
}

fn find_result(input: String, suffix: Int) -> Int {
  let hashed_data =
    { input <> int.to_string(suffix) }
    |> bit_array.from_string
    |> crypto.hash(crypto.Md5, _)
    |> bit_array.base16_encode

  case hashed_data {
    "000000" <> _ -> suffix
    _ -> find_result(input, suffix + 1)
  }
}

pub fn main() -> Nil {
  use <- pocket_watch.callback(fn(elapsed) { io.println("Done in " <> elapsed) })
  task2()
}
