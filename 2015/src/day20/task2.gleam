import gleam/int
import gleam/io
import gleam/result
import gleam/string
import pocket_watch
import simplifile

const path: String = "inputs/day20/input.txt"

fn task2() -> Nil {
  let result =
    simplifile.read(path)
    |> result.lazy_unwrap(fn() { panic as { "Failed to read " <> path } })
    |> string.trim
    |> int.parse
    |> result.lazy_unwrap(fn() { panic as "Couldn't parse input" })
    |> find_lowest_number_with_presents(1)
    |> int.to_string

  io.println(result)
}

fn find_lowest_number_with_presents(presents: Int, house: Int) -> Int {
  case number_of_presents_delivered(house) > presents {
    False -> find_lowest_number_with_presents(presents, house + 1)
    True -> house
  }
}

fn number_of_presents_delivered(house: Int) -> Int {
  use presents, num <- int.range(1, 51, 0)

  case house % num {
    0 -> presents + house / num * 11
    _ -> presents
  }
}

pub fn main() -> Nil {
  use <- pocket_watch.callback(fn(elapsed) { io.println("Done in " <> elapsed) })
  task2()
}
