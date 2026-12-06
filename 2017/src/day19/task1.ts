import path from "node:path";

const PATH = path.join("inputs", "day19", "input.txt");

async function task1() {
   const input = (await Bun.file(PATH).text()).split("\n").filter((line) => line.length);

   let [r, c] = [0, input[0]!.indexOf("|")];
   let direction = [1, 0] as Direction;
   let done = false;
   let result = "";
   while (!done) {
      switch (input[r]![c]) {
         case "+":
            for (let dir of (
               [
                  [-1, 0],
                  [1, 0],
                  [0, -1],
                  [0, 1],
               ] as Direction[]
            ).filter(
               (dir) => !dir.every((diff, i) => Math.abs(diff) === Math.abs(direction[i]!)),
            )) {
               let char = input[r + dir[0]]![c + dir[1]];
               if (char !== " ") {
                  direction = dir;
                  break;
               }
            }
            break;
         case "|":
         case "-":
            break;
         case " ":
            done = true;
            break;
         default:
            result += input[r]![c];
            break;
      }
      r += direction[0];
      c += direction[1];
   }

   console.log(result);
}

type Direction = [1, 0] | [-1, 0] | [0, 1] | [0, -1];

console.time("Task Done");
await task1();
console.timeEnd("Task Done");
