import path from "node:path";

const PATH = path.join("inputs", "day18", "input.txt");

const registers = new Map<string, number>();
async function task1() {
   const instructions = (await Bun.file(PATH).text())
      .trim()
      .split("\n")
      .map((line) => line.split(" "));

   let result = -1;
   let i = 0;
   instructionLoop: while (i < instructions.length) {
      const instruction = instructions[i]!;
      switch (instruction[0]) {
         case "snd":
            result = getValue(instruction[1]!);
            break;
         case "set":
            registers.set(instruction[1]!, getValue(instruction[2]!));
            break;
         case "add":
            registers.set(instruction[1]!, getValue(instruction[1]!) + getValue(instruction[2]!));
            break;
         case "mul":
            registers.set(instruction[1]!, getValue(instruction[1]!) * getValue(instruction[2]!));
            break;
         case "mod":
            registers.set(instruction[1]!, getValue(instruction[1]!) % getValue(instruction[2]!));
            break;
         case "rcv":
            if (getValue(instruction[1]!) === 0) {
               break;
            }
            break instructionLoop;
         case "jgz":
            if (getValue(instruction[1]!) <= 0) {
               break;
            }
            i += getValue(instruction[2]!);
            continue;
         default:
            throw new Error(`Unknown instruction: ${instruction[0]}`);
      }

      i++;
   }
   console.log(result);
}

function getValue(input: string) {
   let num = +input;
   return !Number.isNaN(num) ? num : registers.getOrInsert(input, 0);
}

console.time("Task Done");
await task1();
console.timeEnd("Task Done");
