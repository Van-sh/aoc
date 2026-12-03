import gleam/int
import gleam/io
import gleam/result
import gleam/set.{type Set}
import pocket_watch
import simplifile

const path: String = "inputs/day03/input.txt"

const starting_position: #(Int, Int) = #(0, 0)

type State {
  State(position: #(Int, Int), visited: Set(#(Int, Int)))
}

fn task1() -> Nil {
  let result =
    simplifile.read(path)
    |> result.lazy_unwrap(fn() { panic as { "Failed to read " <> path } })
    |> get_visited_houses(State(
      starting_position,
      set.from_list([starting_position]),
    ))
    |> int.to_string

  io.println(result)
}

fn get_visited_houses(input: String, state: State) -> Int {
  case input {
    "" -> set.size(state.visited)
    "^" <> rest_input ->
      move(state, #(0, -1)) |> get_visited_houses(rest_input, _)
    "v" <> rest_input ->
      move(state, #(0, 1)) |> get_visited_houses(rest_input, _)
    "<" <> rest_input ->
      move(state, #(-1, 0)) |> get_visited_houses(rest_input, _)
    ">" <> rest_input ->
      move(state, #(1, 0)) |> get_visited_houses(rest_input, _)
    _ -> panic as "unexpected character"
  }
}

fn move(state: State, direction: #(Int, Int)) -> State {
  let State(position, visited) = state

  let position = #(position.0 + direction.0, position.1 + direction.1)
  let visited = set.insert(visited, position)

  State(position, visited)
}

pub fn main() -> Nil {
  use <- pocket_watch.callback(fn(elapsed) { io.println("Done in " <> elapsed) })
  task1()
}
