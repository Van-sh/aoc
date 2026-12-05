import path from "node:path";

const PATH = path.join("inputs", "day18", "input.txt");

let instructions: string[][];

async function task2() {
   instructions = (await Bun.file(PATH).text())
      .trim()
      .split("\n")
      .map((line) => line.split(" "));

   let result = 0;
   const programs = [
      { registers: new Map([["p", 0]]), programCounter: 0, waiting: false, messageQueue: [] },
      { registers: new Map([["p", 1]]), programCounter: 0, waiting: false, messageQueue: [] },
   ] as [Program, Program];
   while (
      (programs[0].programCounter < instructions.length ||
         programs[1].programCounter < instructions.length) &&
      (!programs[0].waiting || !programs[1].waiting)
   ) {
      programStepSentSignal(programs, 0);
      if (programStepSentSignal(programs, 1)) result++;
   }

   console.log(result);
}

function getValue(registers: Map<string, number>, input: string) {
   let num = +input;
   return !Number.isNaN(num) ? num : registers.getOrInsert(input, 0);
}

function programStepSentSignal(programs: [Program, Program], p: 0 | 1) {
   let sentSignal = false;

   if (!programs[p].waiting) {
      const instruction = instructions[programs[p].programCounter];
      if (!instruction) {
         return;
      }
      const registers = programs[p].registers;

      switch (instruction[0]) {
         case "snd":
            programs[(p + 1) % 2]!.messageQueue.push(getValue(registers, instruction[1]!));
            programs[(p + 1) % 2]!.waiting = false;
            sentSignal = true;
            break;
         case "set":
            registers.set(instruction[1]!, getValue(registers, instruction[2]!));
            break;
         case "add":
            registers.set(
               instruction[1]!,
               getValue(registers, instruction[1]!) + getValue(registers, instruction[2]!),
            );
            break;
         case "mul":
            registers.set(
               instruction[1]!,
               getValue(registers, instruction[1]!) * getValue(registers, instruction[2]!),
            );
            break;
         case "mod":
            registers.set(
               instruction[1]!,
               getValue(registers, instruction[1]!) % getValue(registers, instruction[2]!),
            );
            break;
         case "rcv":
            if (programs[p].messageQueue.length === 0) {
               programs[p].waiting = true;
               programs[p].programCounter--;
               break;
            }
            registers.set(instruction[1]!, programs[p].messageQueue.shift()!);
            break;
         case "jgz":
            if (getValue(registers, instruction[1]!) <= 0) {
               break;
            }
            programs[p].programCounter += getValue(registers, instruction[2]!);
            return;
         default:
            throw new Error(`Unknown instruction: ${instruction[1]}`);
      }
      programs[p].programCounter++;
   }

   return sentSignal;
}

type Program = {
   registers: Map<string, number>;
   programCounter: number;
   waiting: boolean;
   messageQueue: number[];
};

console.time("Task Done");
await task2();
console.timeEnd("Task Done");
